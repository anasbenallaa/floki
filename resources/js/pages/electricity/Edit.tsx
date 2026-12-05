import { router, useForm, useHttp } from '@inertiajs/react';
import { Badge, Banner, Button, Card, FormLayout, Segment, Text, TextField, Tooltip } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

import { DecimalField } from '@/components/amount-field';
import { DateField } from '@/components/date-field';
import { EditForm } from '@/components/edit-form';
import { ElectricityBreakdown } from '@/components/electricity/breakdown';
import { DeleteElectricityStatement } from '@/components/electricity/delete-statement';
import { DownloadElectricityReceipt } from '@/components/electricity/download-receipt';
import { ElectricityPayment } from '@/components/electricity/payment';
import {
    ElectricityPrintedReceipt,
    electricityReceiptPageSize,
    receiptFileName,
} from '@/components/electricity/printed-receipt';
import { Printed } from '@/components/invoices/printed';
import { Page } from '@/components/page';
import { formatDate } from '@/lib/dates';
import {
    daysBetween,
    type ElectricityCalculation,
    type ElectricityChain,
    electricityCurrency,
    type ElectricityStatement,
    formatDH,
    formatKWh,
    formatScaled,
    type HouseholdMode,
    monthLabel,
    parseScaled,
    scaledOrText,
} from '@/lib/electricity';
import { parseAmount } from '@/lib/money';

interface Props {
    statement: ElectricityStatement | null;
    month: { year: number; month: number };
    chain: ElectricityChain;
    readOn: string;
    dayBasis: number;
    accountName: string;
}

type ReadingData = ReturnType<typeof readingData>;

function readingData(props: Props) {
    const { statement, month, chain, readOn, dayBasis } = props;
    const previousReadOn = new Date(`${readOn}T00:00Z`);
    previousReadOn.setUTCDate(previousReadOn.getUTCDate() - dayBasis);

    return {
        year: month.year,
        month: month.month,
        current_index: statement ? formatScaled(statement.current_index, 3).replaceAll(',', '') : '',
        // The bill of the household is what's usually at hand, so a new receipt starts from it...
        household_mode: (statement?.household_mode ?? 'bill') as HouseholdMode,
        household: statement ? formatScaled(statement.household, 3).replaceAll(',', '') : '',
        household_bill:
            statement?.household_bill != null ? formatScaled(statement.household_bill, 2, 2).replaceAll(',', '') : '',
        read_on: readOn,
        previous_read_on:
            statement?.previous_read_on ?? chain.previous_read_on ?? previousReadOn.toISOString().slice(0, 10),
        notes: statement?.notes ?? '',
        extras: (statement?.extras ?? []).map(({ label, amount }) => ({ label, amount: String(amount / 100) })),
    };
}

/** What the server gets, which counts in Wh and cents. */
function sent(data: ReadingData, chain: ElectricityChain) {
    return {
        ...data,
        current_index: scaledOrText(data.current_index, 3),
        // Only the one that's used is sent, and the server works the other out...
        household: data.household_mode === 'kwh' ? scaledOrText(data.household, 3) : null,
        household_bill: data.household_mode === 'bill' ? scaledOrText(data.household_bill, 2) : null,
        previous_read_on: chain.previous ? null : data.previous_read_on || null,
        extras: data.extras.map(({ label, amount }) => ({ label, amount: parseAmount(amount) })),
    };
}

export default function EditElectricity(props: Props) {
    const { statement, chain, accountName } = props;
    const [paying, setPaying] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const form = useForm<ReadingData>(readingData(props));
    const isLocked = statement?.status === 'confirmed';
    const isFirst = !chain.previous;
    const previousIndex = statement?.previous_index ?? chain.previous_index;
    const preview = usePreview(form.data, chain, statement);
    const errors = form.errors as Record<string, string | undefined>;

    function save(confirm = false) {
        form.transform((data) => ({ ...sent(data, chain), confirm }));
        if (statement) form.patch(`/electricity/${statement.id}`, { preserveScroll: true });
        else form.post('/electricity');
    }

    function confirm() {
        // What's saved is what's shown, so it's confirmed as it is...
        if (statement && !form.isDirty)
            router.post(`/electricity/${statement.id}/confirmation`, {}, { preserveScroll: true });
        else save(true);
    }

    function setExtra(index: number, change: Partial<ReadingData['extras'][number]>) {
        form.setData(
            'extras',
            form.data.extras.map((extra, i) => (i === index ? { ...extra, ...change } : extra)),
        );
    }

    const days = daysBetween(form.data.previous_read_on, form.data.read_on);
    const secondaryActions = statement
        ? [
              statement.paid_on
                  ? {
                        label: 'Mark unpaid',
                        onClick: () => router.delete(`/electricity/${statement.id}/payment`, { preserveScroll: true }),
                    }
                  : { label: 'Mark paid', onClick: () => setPaying(true) },
              { label: 'Delete', tone: 'critical' as const, onClick: () => setDeleting(true) },
          ]
        : [];

    return (
        <Page
            heading={statement ? `${monthLabel(statement)} · ${statement.reference}` : 'New electricity receipt'}
            accessory={
                statement && (
                    <>
                        {isLocked && !statement.paid_on && <Badge tone="info">Confirmed</Badge>}
                        {!isLocked && <Badge>Draft</Badge>}
                        {statement.paid_on && <Badge tone="success">Paid {formatDate(statement.paid_on)}</Badge>}
                    </>
                )
            }
            backTo={{ label: 'Electricity', href: '/electricity' }}
            primaryAction={
                isLocked
                    ? {
                          label: 'Reopen',
                          onClick: () =>
                              router.delete(`/electricity/${statement.id}/confirmation`, { preserveScroll: true }),
                      }
                    : { label: 'Confirm', onClick: confirm, disabled: form.processing }
            }
            secondaryActions={secondaryActions}
        >
            <div className="@container">
                <div className="grid items-start gap-4 @3xl:grid-cols-[minmax(0,1fr)_22rem]">
                    <div className="flex min-w-0 flex-col gap-4">
                        {errors.status && <Banner heading={errors.status} tone="critical" />}
                        {chain.following && (
                            <Banner heading="The next month starts at this reading" tone="warning">
                                {monthLabel(chain.following)} starts at this index, so the index and the reading date
                                stay as they are until it's deleted.
                            </Banner>
                        )}
                        <EditForm form={form} onSave={() => save()}>
                            <Card heading={statement ? 'Reading' : monthLabel(form.data)}>
                                <FormLayout>
                                    {!statement && (
                                        <FormLayout.Group>
                                            <TextField
                                                label="Month"
                                                value={String(form.data.month)}
                                                onChange={(month) => form.setData('month', Number(month))}
                                                error={errors.month}
                                                autoComplete="off"
                                            />
                                            <TextField
                                                label="Year"
                                                value={String(form.data.year)}
                                                onChange={(year) => form.setData('year', Number(year))}
                                                error={errors.year}
                                                autoComplete="off"
                                            />
                                        </FormLayout.Group>
                                    )}
                                    <FormLayout.Group>
                                        <TextField
                                            label="Previous index (kWh)"
                                            value={formatScaled(previousIndex, 3)}
                                            details={
                                                isFirst
                                                    ? 'The starting index of the electricity settings.'
                                                    : `Where ${monthLabel(chain.previous!)} ended.`
                                            }
                                            disabled
                                        />
                                        <DecimalField
                                            label="New index (kWh)"
                                            value={form.data.current_index}
                                            onChange={(index) => form.setData('current_index', index)}
                                            error={errors.current_index}
                                            disabled={isLocked}
                                            required
                                        />
                                    </FormLayout.Group>
                                    <Segment
                                        accessibilityLabel="Household consumption"
                                        inlineSize="fill"
                                        options={[
                                            { value: 'bill', label: 'From the bill amount' },
                                            { value: 'kwh', label: 'From the kWh' },
                                        ]}
                                        value={form.data.household_mode}
                                        onChange={(mode) => form.setData('household_mode', mode as HouseholdMode)}
                                    />
                                    {form.data.household_mode === 'bill' ? (
                                        <DecimalField
                                            label="Household bill (TTC)"
                                            prefix={electricityCurrency}
                                            value={form.data.household_bill}
                                            onChange={(bill) => form.setData('household_bill', bill)}
                                            error={errors.household_bill}
                                            details={householdDetails(preview.calculation, accountName)}
                                            disabled={isLocked}
                                            required
                                        />
                                    ) : (
                                        <DecimalField
                                            label="Household consumption (kWh)"
                                            value={form.data.household}
                                            onChange={(household) => form.setData('household', household)}
                                            error={errors.household}
                                            details={`The whole house, from the official bill. It chooses the tranche and the household's TPPAN, while ${accountName} pays for her own kWh.`}
                                            disabled={isLocked}
                                            required
                                        />
                                    )}
                                    <FormLayout.Group>
                                        <DateField
                                            label="Previous reading"
                                            value={form.data.previous_read_on}
                                            onChange={(date) => form.setData('previous_read_on', date)}
                                            error={errors.previous_read_on}
                                            disabled={isLocked || !isFirst}
                                        />
                                        <DateField
                                            label="Reading date"
                                            value={form.data.read_on}
                                            onChange={(date) => form.setData('read_on', date)}
                                            error={errors.read_on}
                                            details={Number.isFinite(days) ? `${days} days` : undefined}
                                            disabled={isLocked}
                                            required
                                        />
                                    </FormLayout.Group>
                                    <TextField
                                        label="Notes (optional)"
                                        value={form.data.notes}
                                        onChange={(notes) => form.setData('notes', notes)}
                                        error={errors.notes}
                                        multiline={2}
                                        maxLength={2000}
                                        disabled={isLocked}
                                    />
                                </FormLayout>
                            </Card>
                            <Card
                                heading="Extra charges"
                                tooltip={`Each one is added in full to ${accountName}'s total, without VAT.`}
                            >
                                <div className="flex flex-col gap-3">
                                    {form.data.extras.length === 0 && <Text color="subdued">No extra charges.</Text>}
                                    {form.data.extras.map((extra, index) => (
                                        <div key={index} className="flex items-start gap-2">
                                            <div className="min-w-0 flex-1">
                                                <TextField
                                                    label="Label"
                                                    value={extra.label}
                                                    onChange={(label) => setExtra(index, { label })}
                                                    error={errors[`extras.${index}.label`]}
                                                    maxLength={120}
                                                    autoComplete="off"
                                                    disabled={isLocked}
                                                />
                                            </div>
                                            <div className="w-36">
                                                <DecimalField
                                                    label="Amount"
                                                    prefix={electricityCurrency}
                                                    value={extra.amount}
                                                    onChange={(amount) => setExtra(index, { amount })}
                                                    error={errors[`extras.${index}.amount`]}
                                                    disabled={isLocked}
                                                />
                                            </div>
                                            <div className="pt-6">
                                                <Button
                                                    variant="tertiary"
                                                    icon="delete"
                                                    accessibilityLabel="Remove"
                                                    disabled={isLocked}
                                                    onClick={() =>
                                                        form.setData(
                                                            'extras',
                                                            form.data.extras.filter((_, i) => i !== index),
                                                        )
                                                    }
                                                />
                                            </div>
                                        </div>
                                    ))}
                                    {!isLocked && form.data.extras.length < 12 && (
                                        <div>
                                            <Button
                                                icon="plus"
                                                onClick={() =>
                                                    form.setData('extras', [
                                                        ...form.data.extras,
                                                        { label: '', amount: '' },
                                                    ])
                                                }
                                            >
                                                Add extra charge
                                            </Button>
                                        </div>
                                    )}
                                </div>
                            </Card>
                        </EditForm>
                    </div>
                    <Card
                        heading="Receipt"
                        actions={
                            <ReceiptActions
                                statement={statement}
                                accountName={accountName}
                                canPrint={Boolean(preview.calculation)}
                            />
                        }
                    >
                        {preview.calculation ? (
                            <div className={preview.error ? 'opacity-50' : undefined}>
                                <ElectricityBreakdown calculation={preview.calculation} accountName={accountName} />
                            </div>
                        ) : (
                            <Text color="subdued">
                                Write the new index and the household's consumption to see {accountName}'s receipt.
                            </Text>
                        )}
                        {preview.error && <p className="mt-3 text-[13px] text-red-700">{preview.error}</p>}
                    </Card>
                    {preview.calculation && (
                        <Printed
                            title={statement ? receiptFileName(statement.reference) : 'Electricity receipt'}
                            size={electricityReceiptPageSize}
                        >
                            <ElectricityPrintedReceipt
                                calculation={preview.calculation}
                                accountName={accountName}
                                month={statement ?? form.data}
                                reference={statement?.reference}
                                previousIndex={previousIndex}
                                currentIndex={parseScaled(form.data.current_index, 3) ?? statement?.current_index ?? 0}
                                previousReadOn={form.data.previous_read_on}
                                readOn={form.data.read_on}
                                paidOn={statement?.paid_on}
                            />
                        </Printed>
                    )}
                </div>
            </div>
            {statement && (
                <>
                    <ElectricityPayment
                        key={statement.paid_on ?? ''}
                        statement={statement}
                        open={paying}
                        onClose={() => setPaying(false)}
                    />
                    <DeleteElectricityStatement
                        statement={statement}
                        open={deleting}
                        onClose={() => setDeleting(false)}
                    />
                </>
            )}
        </Page>
    );
}

/** What the household's bill comes to in kWh, as far as it's calculated. */
function householdDetails(calculation: ElectricityCalculation | undefined, accountName: string) {
    const source = calculation?.household_source;
    if (!source) {
        return `The total of the whole house's bill, with VAT. The household's kWh are worked out from it, and they choose the tranche and the TPPAN, while ${accountName} pays for her own kWh.`;
    }

    return source.exact
        ? `The household used ${formatKWh(calculation.household)}.`
        : `The household used about ${formatKWh(calculation.household)}, which costs ${formatDH(source.computed)}. That's the closest to the bill.`;
}

function ReceiptActions({
    statement,
    accountName,
    canPrint,
}: {
    statement: ElectricityStatement | null;
    accountName: string;
    canPrint: boolean;
}) {
    return (
        <div className="flex items-center">
            {statement && <DownloadElectricityReceipt statement={statement} accountName={accountName} />}
            <Tooltip content={canPrint ? 'Print receipt' : 'Write the reading to print the receipt'}>
                <span className="inline-flex">
                    <Button
                        variant="tertiary"
                        icon="print"
                        accessibilityLabel={canPrint ? 'Print receipt' : 'Write the reading to print the receipt'}
                        disabled={!canPrint}
                        onClick={() => window.print()}
                    />
                </span>
            </Tooltip>
        </div>
    );
}

/** Calculates the receipt on the server as the reading changes, starting with the saved one. */
function usePreview(data: ReadingData, chain: ElectricityChain, statement: ElectricityStatement | null) {
    const http = useHttp<Record<string, never>, ElectricityCalculation>({});
    const [calculation, setCalculation] = useState(statement?.calculation);
    const [error, setError] = useState<string>();
    const payload = JSON.stringify({ ...sent(data, chain), statement_id: statement?.id ?? null });
    const isComplete =
        data.current_index.trim() !== '' &&
        (data.household_mode === 'bill' ? data.household_bill : data.household).trim() !== '';

    useEffect(() => {
        if (!isComplete) return;

        const timer = setTimeout(async () => {
            http.cancel();
            http.transform(() => JSON.parse(payload));
            try {
                setCalculation(await http.post('/electricity/preview'));
                setError(undefined);
            } catch (failure) {
                if (failure instanceof Error && failure.name === 'HttpCancelledError') return;
                setError(Object.values(http.errors)[0] ?? "The receipt couldn't be calculated.");
            }
        }, 400);

        return () => clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [payload, isComplete]);

    return { calculation, error };
}
