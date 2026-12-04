import { RichTextEditor } from '@xco-agency/corex-ui';
import {
    type ClipboardEvent,
    type MouseEvent,
    type Ref,
    useEffect,
    useImperativeHandle,
    useRef,
    useState,
} from 'react';

import { placeCursor, selectionIn, textOf, type TextSelection, textToHTML } from '@/lib/invoices/badges';
import { variable, type VariableGroup } from '@/lib/invoices/variables';

export interface VariablesFieldHandle {
    /** Puts the variable in the place of what's selected. */
    insert: (key: string) => void;
}

interface Props {
    ref: Ref<VariablesFieldHandle>;
    label: string;
    value: string;
    multiline: boolean;
    variables: VariableGroup[];
    onChange: (value: string) => void;
    /** Called when a variable is clicked, which is selected then. */
    onVariable: (badge: HTMLElement) => void;
}

const maxLength = 5000;

/** Corex's editor without its toolbar, as its text field can't have badges. */
export function VariablesField({ ref, label, value, multiline, variables, onChange, onVariable }: Props) {
    const field = useRef<HTMLDivElement>(null);
    const selection = useRef<TextSelection>(null);
    const cursor = useRef<number>(null);
    const [content, setContent] = useState(() => ({ text: value, html: textToHTML(value, variables), typed: false }));

    const surface = () => field.current!.querySelector<HTMLElement>('[role=textbox]')!;

    // Anything but typing, like undoing a change, starts over with new badges...
    if (content.text !== value) {
        setContent({ text: value, html: textToHTML(value, variables), typed: false });
    }

    useEffect(() => {
        const element = surface();

        element.contentEditable = 'plaintext-only';
        element.spellcheck = false;
        element.ariaLabel = label;
        element.ariaMultiLine = String(multiline);
    }, [label, multiline]);

    useEffect(() => {
        const element = surface();
        if (content.typed || (cursor.current === null && element !== document.activeElement)) return;

        element.focus();
        placeCursor(element, cursor.current ?? content.text.length);
        cursor.current = null;
    }, [content]);

    function type(html: string) {
        const element = surface();
        const typed = textOf(element);
        const text = (multiline ? typed : typed.replaceAll('\n', ' ')).slice(0, maxLength);
        const typedVariable = [...element.childNodes].some((node) => node instanceof Text && node.data.match(variable));

        if (text === typed && !typedVariable) {
            setContent({ text, html, typed: true });
        } else {
            cursor.current = selectionIn(element)?.end ?? text.length;
            setContent({ text, html: textToHTML(text, variables), typed: false });
        }

        if (text !== value) onChange(text);
    }

    function replace({ start, end }: TextSelection, text: string) {
        cursor.current = start + text.length;
        onChange((value.slice(0, start) + text + value.slice(end)).slice(0, maxLength));
    }

    useImperativeHandle(ref, () => ({
        insert: (key) => replace(selection.current ?? { start: value.length, end: value.length }, `{{${key}}}`),
    }));

    /** Other fields get the variables as text, and turn them into badges again. */
    function copy(event: ClipboardEvent) {
        const selected = selectionIn(surface());
        if (!selected || selected.start === selected.end) return;

        event.preventDefault();
        event.clipboardData.setData('text/plain', value.slice(selected.start, selected.end));
        if (event.type === 'cut') replace(selected, '');
    }

    function click(event: MouseEvent) {
        const badge = (event.target as Element).closest<HTMLElement>('[data-variable]');
        if (!badge) return;

        const range = document.createRange();
        range.selectNode(badge);
        getSelection()?.removeAllRanges();
        getSelection()?.addRange(range);
        onVariable(badge);
    }

    return (
        <div
            onBlur={() => (selection.current = selectionIn(surface()) ?? selection.current)}
            onKeyDown={(event) => !multiline && event.key === 'Enter' && event.preventDefault()}
            onCopy={copy}
            onCut={copy}
            onClick={click}
        >
            <RichTextEditor
                ref={field}
                value={content.html}
                placeholder=""
                minHeight={multiline ? '52px' : '30px'}
                className="variables-field"
                onChange={type}
            />
        </div>
    );
}
