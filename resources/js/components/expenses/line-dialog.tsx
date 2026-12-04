import { FormLayout, Modal, MoneyField, Segment, Select, TextField } from '@xco-agency/corex-ui';
import { useEffect, useRef, useState } from 'react';

import { Form } from '@/components/form';
import { createLine, type Line, type LineType, months, parseAmount, repeat, type Repetition } from '@/lib/expenses';

const types: { value: LineType; label: string }[] = [
    { value: 'fixed', label: 'Fixed' },
    { value: 'variable', label: 'Variable' },
    { value: 'income', label: 'Income' },
];

const intervals = [
    { value: '1', label: 'Every month' },
    { value: '2', label: 'Every 2 months' },
    { value: '3', label: 'Every 3 months' },
    { value: '6', label: 'Every 6 months' },
    { value: '12', label: 'Once a year' },
];

interface Props {
    /** The line to change, or the type of a new one. */
    of: Line | LineType;
    open: boolean;
    currency: 'MAD' | 'USD';
    currentMonth?: number;
    onSave: (line: Line) => void;
    onDelete: (line: Line) => void;
    onClose: () => void;
}

export function LineDialog({ of, open, currency, currentMonth = 0, onSave, onDelete, onClose }: Props) {
    const nameField = useRef<HTMLElement>(null);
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
    const kind = type === 'income' ? 'income' : 'expense';

    useEffect(() => {
        if (!open) return;

        // The dialog can't have the focus before it's shown...
        const frame = requestAnimationFrame(() => nameField.current?.focus());

        return () => cancelAnimationFrame(frame);
    }, [open]);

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
            heading={`${line ? 'Edit' : 'Add'} ${kind}`}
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
                {type !== 'variable' && (
                    <>
                        <FormLayout.Group>
                            <MoneyField
                                label="Amount"
                                value={repeats.amount}
                                onChange={(amount) => setRepeats({ ...repeats, amount })}
                                currencyCode={currency}
                            />
                            <Select
                                label="Repeats"
                                options={intervals}
                                value={repeats.every}
                                onChange={(every) => setRepeats({ ...repeats, every })}
                            />
                        </FormLayout.Group>
                        <Select
                            label={line ? 'Change the months from' : 'From'}
                            options={months.map((label, month) => ({ value: String(month), label }))}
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
