import { Button, InlineError, TextField } from '@xco-agency/corex-ui';
import type { Ref } from 'react';

import { AmountField, DecimalField } from '@/components/amount-field';
import { incomeCurrency } from '@/lib/income';
import { amountOf, type LineData, newLine, totalOf } from '@/lib/invoices/lines';
import { formatMoney } from '@/lib/money';

/** The server takes no more. */
const maxLines = 50;

interface Props {
    lines: LineData[];
    onChange: (lines: LineData[]) => void;
    errors: Partial<Record<string, string>>;
    /** For the price of the first line. */
    priceRef?: Ref<HTMLElement>;
    /** Dirhams, unless the client pays in euros. */
    currency?: string;
}

/** The services on an invoice, which add up to its total. */
export function LinesField({ lines, onChange, errors, priceRef, currency = incomeCurrency }: Props) {
    const change = (key: string, changes: Partial<LineData>) =>
        onChange(lines.map((line) => (line.key === key ? { ...line, ...changes } : line)));

    return (
        <div className="flex flex-col gap-4 text-[13px] text-neutral-950">
            {lines.map((line, index) => {
                const errorOf = (field: keyof LineData) => errors[`lines.${index}.${field}`];

                return (
                    <div key={line.key} className="flex flex-col gap-3 border-b border-neutral-200 pb-4">
                        <div className="-my-1 flex items-center gap-2">
                            <h3 className="flex-1 font-semibold">Line {index + 1}</h3>
                            <span className="text-neutral-600 tabular-nums">
                                {formatMoney(amountOf(line), currency)}
                            </span>
                            <Button
                                variant="tertiary"
                                tone="critical"
                                icon="delete"
                                accessibilityLabel={`Remove line ${index + 1}`}
                                disabled={lines.length === 1}
                                onClick={() => onChange(lines.filter(({ key }) => key !== line.key))}
                            />
                        </div>
                        <TextField
                            label="Description"
                            value={line.description}
                            onChange={(description) => change(line.key, { description })}
                            error={errorOf('description')}
                            maxLength={255}
                            multiline={2}
                            required
                        />
                        <div className="grid grid-cols-[minmax(0,2fr)_minmax(0,3fr)] items-start gap-3">
                            <DecimalField
                                label="Quantity"
                                value={line.quantity}
                                onChange={(quantity) => change(line.key, { quantity })}
                                error={errorOf('quantity')}
                                required
                            />
                            <AmountField
                                ref={index === 0 ? priceRef : undefined}
                                label="Unit price"
                                currency={currency}
                                value={line.price}
                                onChange={(price) => change(line.key, { price })}
                                error={errorOf('price')}
                                required
                            />
                        </div>
                    </div>
                );
            })}
            <div className="flex items-center justify-between gap-3">
                <Button icon="plus" disabled={lines.length >= maxLines} onClick={() => onChange([...lines, newLine()])}>
                    Add line
                </Button>
                <span className="font-semibold tabular-nums">Total {formatMoney(totalOf(lines), currency)}</span>
            </div>
            <InlineError message={errors.lines} />
        </div>
    );
}
