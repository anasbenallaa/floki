import { type VariableGroup, variable } from '@/lib/invoices/variables';

/** Places in a text, which count a variable as the {{key}} that it's kept as. */
export interface TextSelection {
    start: number;
    end: number;
}

/** A text with a badge for each of its variables. */
export function textToHTML(text: string, groups: VariableGroup[]) {
    if (text === '') return '';

    const labels = new Map(groups.flatMap(({ variables }) => variables.map(({ key, label }) => [key, label])));
    const html = escapeHTML(text).replace(variable, (unknown, key: string) => {
        const label = labels.get(key);

        return label
            ? `<span data-variable="${key}" contenteditable="false"><s-badge tone="info" icon="database">${escapeHTML(label)}</s-badge></span>`
            : unknown;
    });

    // Without it, browsers don't show a new line at the end...
    return `${html}<br>`;
}

function escapeHTML(text: string) {
    return text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
}

export function textOf(element: Element) {
    const text = serialize(element);

    return text.endsWith('\n') ? text.slice(0, -1) : text;
}

function serialize(node: Node): string {
    if (node instanceof Text) return node.data.replaceAll(' ', ' ');
    if (node instanceof HTMLBRElement) return '\n';
    if (node instanceof HTMLElement && node.dataset.variable) return `{{${node.dataset.variable}}}`;

    return Array.from(node.childNodes, serialize).join('');
}

export function selectionIn(element: Element): TextSelection | undefined {
    const selection = getSelection();
    if (!selection?.rangeCount || !element.contains(selection.anchorNode)) return;

    const range = selection.getRangeAt(0);
    const before = document.createRange();
    before.setStart(element, 0);
    before.setEnd(range.startContainer, range.startOffset);

    const start = serialize(before.cloneContents()).length;

    return { start, end: start + serialize(range.cloneContents()).length };
}

export function placeCursor(element: Element, position: number) {
    const range = document.createRange();
    range.selectNodeContents(element);
    range.collapse();

    for (const node of element.childNodes) {
        const { length } = serialize(node);

        if (node instanceof Text && position <= length) {
            range.setStart(node, position);
            break;
        }
        if (position <= 0) {
            range.setStartBefore(node);
            break;
        }
        position -= length;
    }

    range.collapse(true);
    getSelection()?.removeAllRanges();
    getSelection()?.addRange(range);
}
