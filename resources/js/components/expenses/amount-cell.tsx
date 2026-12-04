import { type ClipboardEvent, type KeyboardEvent, type MouseEvent, useRef, useState } from 'react';
import { flushSync } from 'react-dom';

import { formatAmount, parseAmount } from '@/lib/expenses';

interface Props {
    label: string;
    amount: number;
    /** Whether the month is still to come. */
    planned: boolean;
    onChange: (amount: number) => void;
    /** Gets the rows and columns that were copied, where null is no amount. */
    onPaste: (amounts: (number | null)[][]) => void;
}

/** Works like the cells of a spreadsheet, and needs a table in which every row has twelve of them. */
export function AmountCell({ label, amount, planned, onChange, onPaste }: Props) {
    const [text, setText] = useState<string>();
    const before = useRef(amount);

    function change(text: string) {
        const amount = parseAmount(text);
        if (amount === null || /[^\d\s.,−-]/.test(text)) return;

        setText(text);
        onChange(amount);
    }

    function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
        const { key, shiftKey, currentTarget: input } = event;
        const { selectionStart: start, selectionEnd: end, value } = input;
        const allSelected = start === 0 && end === value.length;
        const steps: Record<string, number | false> = {
            ArrowUp: -12,
            ArrowDown: 12,
            Enter: shiftKey ? -12 : 12,
            ArrowLeft: (allSelected || end === 0) && -1,
            ArrowRight: (allSelected || start === value.length) && 1,
        };

        if (key === 'Escape') {
            flushSync(() => {
                setText(undefined);
                onChange(before.current);
            });
            input.select();
        } else if (steps[key]) {
            const cells = [...input.closest('table')!.querySelectorAll('input')];

            event.preventDefault();
            cells[cells.indexOf(input) + steps[key]]?.focus();
        }
    }

    // The first click selects the amount, so typing replaces it...
    function onMouseDown(event: MouseEvent<HTMLInputElement>) {
        if (document.activeElement === event.currentTarget) return;

        event.preventDefault();
        event.currentTarget.focus();
    }

    function paste(event: ClipboardEvent) {
        const rows = event.clipboardData
            .getData('text')
            .replace(/\r?\n$/, '')
            .split(/\r?\n/);

        event.preventDefault();
        setText(undefined);
        onPaste(rows.map((row) => row.split('\t').map(parseAmount)));
    }

    return (
        <input
            type="text"
            inputMode="decimal"
            autoComplete="off"
            aria-label={label}
            placeholder="–"
            value={text ?? (amount === 0 ? '' : formatAmount(amount))}
            maxLength={16}
            onFocus={(event) => {
                before.current = amount;
                event.currentTarget.select();
            }}
            onBlur={() => setText(undefined)}
            onChange={(event) => change(event.currentTarget.value)}
            onKeyDown={onKeyDown}
            onMouseDown={onMouseDown}
            onPaste={paste}
            className={`block h-9 w-full rounded-md bg-transparent px-1.5 text-right tabular-nums ring-inset outline-none placeholder:text-neutral-400 hover:bg-black/4 focus:bg-white focus:text-neutral-950 focus:ring-2 focus:ring-[#005bd3] pointer-coarse:h-11 pointer-coarse:text-[16px] ${planned ? 'text-neutral-500' : 'text-neutral-900'}`}
        />
    );
}
