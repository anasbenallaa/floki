import { FormLayout, Modal, Segment, TextField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AmountField } from '@/components/amount-field';
import { ComboboxField } from '@/components/combobox-field';
import { Form } from '@/components/form';
import { createLine, type Line, type LineType, months, repeat, type Repetition } from '@/lib/expenses';
import { parseAmount } from '@/lib/money';
import { findIn } from '@/lib/search';
import { useDialogFocus } from '@/lib/use-dialog-focus';

const types: { value: LineType; label: string }[] = [
    { value: 'fixed', label: 'Fixed' },
    { value: 'variable', label: 'Variable' },
];

const findIntervals = findIn([
    { value: '1', label: 'Every month' },
    { value: '2', label: 'Every 2 months' },
    { value: '3', label: 'Every 3 months' },
    { value: '6', label: 'Every 6 months' },
    { value: '12', label: 'Once a year' },
]);

const findMonths = findIn(months.map((label, month) => ({ value: String(month), label })));

interface Props {
    /** The line to change, or the type of a new one. */
    of: Line | LineType;
    open: boolean;
    currency: string;
    currentMonth?: number;
    onSave: (line: Line) => void;
    onDelete: (line: Line) => void;
    onClose: () => void;
}

export function LineDialog({ of, open, currency, currentMonth = 0, onSave, onDelete, onClose }: Props) {
    const nameField = useDialogFocus(open);
    const line = typeof of === 'string' ? undefined : of;
    const [type, setType] = useState(typeof of === 'string' ? of : of.type);
    const [name, setName] = useState(line?.name ?? '');
    const [start] = useState(() => ({
        amount: line?.repeats ? String(line.repeats.amount / 100) : '',
        every: String(line?.repeats?.every ?? 1),
        from: String(line ? nextMonth(line.repeats, currentMonth) : 0),
    }));
    const [repeats, setRepeats] = useState(start);
    const amount = parseAmount(repeats.amount) ?? 0;

    function save() {
        if (!name.trim()) return;

        const saved = { ...(line ?? createLine({ type, name })), type, name: name.trim() };

        if (type === 'variable' || !amount) {
            onSave({ ...saved, repeats: null });
        } else if (repeats === start) {
            onSave(saved);
        } else {
            onSave(repeat(saved, { amount, every: Number(repeats.every), from: Number(repeats.from) }));
        }
    }

    return (
        <Modal
            heading={line ? 'Edit expense' : 'Add expense'}
            open={open}
            onClose={onClose}
            primaryAction={{ content: line ? 'Done' : 'Add', disabled: !name.trim(), onAction: save }}
            secondaryActions={[
                { content: 'Cancel', onAction: onClose },
                ...(line ? [{ content: 'Delete', destructive: true, onAction: () => onDelete(line) }] : []),
            ]}
        >
            <Form processing={false} onSubmit={save}>
                <Segment accessibilityLabel="Type" options={types} value={type} onChange={setType} inlineSize="fill" />
                <TextField
                    ref={nameField}
                    label="Name"
                    value={name}
                    onChange={setName}
                    maxLength={100}
                    autoComplete="off"
                    required
                />
                {type === 'fixed' && (
                    <>
                        <FormLayout.Group>
                            <AmountField
                                label="Amount"
                                value={repeats.amount}
                                onChange={(amount) => setRepeats({ ...repeats, amount })}
                                currency={currency}
                            />
                            <ComboboxField
                                label="Repeats"
                                find={findIntervals}
                                value={repeats.every}
                                onChange={(every) => setRepeats({ ...repeats, every })}
                            />
                        </FormLayout.Group>
                        <ComboboxField
                            label={line ? 'Change the months from' : 'From'}
                            find={findMonths}
                            value={repeats.from}
                            onChange={(from) => setRepeats({ ...repeats, from })}
                            details="The months are filled in up to December, and you can still change each of them. Leave the amount empty to fill them in yourself."
                        />
                    </>
                )}
            </Form>
        </Modal>
    );
}

/** When a line is next due, as the months before that have already been paid. */
function nextMonth(repeats: Repetition | null, currentMonth: number) {
    if (!repeats) return currentMonth;

    let month = repeats.from;
    while (month < currentMonth) month += repeats.every;

    return month < 12 ? month : repeats.from;
}
