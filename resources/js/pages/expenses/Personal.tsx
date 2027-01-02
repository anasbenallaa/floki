import { router, useForm } from '@inertiajs/react';
import { Badge, Button, Card, EmptyState, FormLayout, MetricCard, Modal, Table, TextField } from '@xco-agency/corex-ui';
import { type FormEvent, useRef, useState } from 'react';

import { AmountField } from '@/components/amount-field';
import { Form } from '@/components/form';
import { Page } from '@/components/page';
import { months } from '@/lib/expenses';
import { formatAmount, parseAmount } from '@/lib/money';
import { expenseViews } from '@/lib/organizations';
import { useDialogFocus } from '@/lib/use-dialog-focus';

interface PersonalExpense {
    id: number;
    date: string;
    label: string;
    amount: number;
    note: string | null;
}

interface DayGroup {
    date: string;
    total: number;
    entries: PersonalExpense[];
}

interface Props {
    year: number;
    month: number;
    firstYear: number;
    lastYear: number;
    today: string;
    currency: string;
    total: number;
    count: number;
    days: DayGroup[];
    recentLabels: string[];
}

function formatDH(cents: number) {
    return `${formatAmount(cents)} DH`;
}

function formatDayHeading(iso: string) {
    const [y, m, d] = iso.split('-');
    const parsed = new Date(`${iso}T00:00`);
    const weekday = parsed.toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' });
    return { numeric: `${d}/${m}/${y}`, friendly: weekday };
}

function defaultDateForMonth(year: number, month: number, today: string) {
    const prefix = `${year}-${String(month).padStart(2, '0')}-`;
    if (today.startsWith(prefix)) return today;
    return `${prefix}01`;
}

function focusInnerInput(el: HTMLElement | null) {
    if (!el) return;
    const inner = el.shadowRoot?.querySelector('input') ?? (el instanceof HTMLInputElement ? el : null);
    inner?.focus();
}

export default function PersonalExpenses({
    year,
    month,
    firstYear,
    lastYear,
    today,
    total,
    count,
    days,
    recentLabels,
}: Props) {
    const labelRef = useRef<HTMLElement>(null);
    const amountRef = useRef<HTMLElement>(null);
    const [editing, setEditing] = useState<{ entry: PersonalExpense; key: number } | null>(null);
    const [deletingId, setDeletingId] = useState<number | null>(null);

    const quickForm = useForm({
        date: defaultDateForMonth(year, month, today),
        label: '',
        amount: '',
        note: '',
    });

    const todayGroup = days.find((d) => d.date === today);
    const dailyAverage = days.length > 0 ? Math.round(total / days.length) : 0;

    function prevMonth() {
        if (month === 1) {
            if (year <= firstYear) return;
            router.visit(`/expenses/personal/${year - 1}/12`);
        } else {
            router.visit(`/expenses/personal/${year}/${month - 1}`);
        }
    }

    function nextMonth() {
        if (month === 12) {
            if (year >= lastYear) return;
            router.visit(`/expenses/personal/${year + 1}/1`);
        } else {
            router.visit(`/expenses/personal/${year}/${month + 1}`);
        }
    }

    const canPrev = !(year === firstYear && month === 1);
    const canNext = !(year === lastYear && month === 12);

    function submitQuickAdd(event?: FormEvent) {
        event?.preventDefault();
        const label = quickForm.data.label.trim();
        const cents = parseAmount(quickForm.data.amount);
        if (!label || !cents || cents <= 0) return;

        quickForm.transform((data) => ({
            date: data.date || today,
            label: data.label.trim(),
            amount: cents,
            note: data.note.trim() || null,
        }));

        quickForm.post('/expenses/personal', {
            preserveScroll: true,
            onSuccess: () => {
                quickForm.setData((prev) => ({
                    ...prev,
                    label: '',
                    amount: '',
                    note: '',
                }));
                requestAnimationFrame(() => focusInnerInput(labelRef.current));
            },
        });
    }

    function pickSuggestion(label: string) {
        quickForm.setData('label', label);
        requestAnimationFrame(() => focusInnerInput(amountRef.current));
    }

    function addForDay(dayDate: string) {
        quickForm.setData('date', dayDate);
        requestAnimationFrame(() => focusInnerInput(labelRef.current));
    }

    function removeEntry(entry: PersonalExpense) {
        setDeletingId(entry.id);
        router.delete(`/expenses/personal/${entry.id}`, {
            preserveScroll: true,
            onFinish: () => setDeletingId(null),
        });
    }

    const parsedQuickAmount = parseAmount(quickForm.data.amount);
    const canQuickSubmit =
        !quickForm.processing && quickForm.data.label.trim().length > 0 && !!parsedQuickAmount && parsedQuickAmount > 0;

    return (
        <Page
            heading="Expenses"
            views={expenseViews(year, 'personal')}
            inlineSize="base"
            controls={
                <nav aria-label="Month" className="flex items-center gap-1 font-medium tabular-nums">
                    <Button
                        variant="tertiary"
                        icon="chevron-left"
                        accessibilityLabel="Previous month"
                        disabled={!canPrev}
                        onClick={prevMonth}
                    />
                    <span className="min-w-28 text-center">
                        {months[month - 1]} {year}
                    </span>
                    <Button
                        variant="tertiary"
                        icon="chevron-right"
                        accessibilityLabel="Next month"
                        disabled={!canNext}
                        onClick={nextMonth}
                    />
                </nav>
            }
        >
            <div className="flex flex-col gap-4 max-md:pt-2">
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                    <MetricCard title={`${months[month - 1]} total`} value={formatDH(total)} />
                    <MetricCard
                        title={todayGroup ? 'Today' : 'Average per active day'}
                        value={formatDH(todayGroup ? todayGroup.total : dailyAverage)}
                    />
                    <MetricCard
                        title="Entries"
                        value={String(count)}
                        tooltip={days.length === 1 ? '1 day logged' : `${days.length} days logged`}
                    />
                </div>

                <Card>
                    <form onSubmit={submitQuickAdd} className="flex flex-col gap-3">
                        <div className="grid grid-cols-1 items-end gap-2.5 sm:grid-cols-[140px_1fr_140px_auto]">
                            <div className="flex flex-col gap-1">
                                <label
                                    htmlFor="personal-expense-date"
                                    className="text-[13px] font-medium text-neutral-700"
                                >
                                    Date
                                </label>
                                <input
                                    id="personal-expense-date"
                                    type="date"
                                    value={quickForm.data.date}
                                    onChange={(e) => quickForm.setData('date', e.target.value)}
                                    className="h-8 rounded-lg border border-neutral-300 bg-white px-2.5 text-[13px] text-neutral-900 shadow-xs outline-none focus:border-neutral-500"
                                />
                            </div>
                            <TextField
                                ref={labelRef}
                                label="What did you spend on?"
                                placeholder="Gheda, Taxi, Recharge..."
                                value={quickForm.data.label}
                                onChange={(value) => quickForm.setData('label', value)}
                                error={quickForm.errors.label}
                                maxLength={100}
                                autoComplete="off"
                            />
                            <AmountField
                                ref={amountRef}
                                label="Amount"
                                currency="DH"
                                placeholder="0.00"
                                value={quickForm.data.amount}
                                onChange={(value) => quickForm.setData('amount', value)}
                                error={quickForm.errors.amount}
                            />
                            <Button
                                type="submit"
                                variant="primary"
                                loading={quickForm.processing}
                                disabled={!canQuickSubmit}
                            >
                                Add
                            </Button>
                        </div>

                        <TextField
                            label="Note (optional)"
                            labelAccessibilityVisibility="exclusive"
                            placeholder="Optional note..."
                            value={quickForm.data.note}
                            onChange={(value) => quickForm.setData('note', value)}
                            error={quickForm.errors.note}
                            maxLength={500}
                            autoComplete="off"
                        />

                        {recentLabels.length > 0 && (
                            <div className="flex flex-wrap items-center gap-1.5 pt-0.5">
                                <span className="text-xs text-neutral-500">Recent:</span>
                                {recentLabels.map((label) => (
                                    <button
                                        key={label}
                                        type="button"
                                        onClick={() => pickSuggestion(label)}
                                        className="cursor-pointer rounded-full border border-neutral-200 bg-neutral-50 px-2.5 py-0.5 text-xs text-neutral-700 transition-colors hover:border-neutral-300 hover:bg-neutral-100"
                                    >
                                        {label}
                                    </button>
                                ))}
                            </div>
                        )}
                    </form>
                </Card>

                {days.length === 0 ? (
                    <Card>
                        <EmptyState heading={`No personal expenses in ${months[month - 1]} ${year}`}>
                            Log your daily spending above — taxi, lunch, recharge, or anything else. Personal entries
                            stay separate from your self-employed and LLC books.
                        </EmptyState>
                    </Card>
                ) : (
                    days.map((day) => {
                        const { numeric, friendly } = formatDayHeading(day.date);
                        const isToday = day.date === today;

                        return (
                            <Card key={day.date} padding="none">
                                <div className="flex items-center justify-between border-b border-neutral-200 px-4 py-2.5">
                                    <div className="flex items-center gap-2">
                                        <span className="font-semibold text-neutral-900 tabular-nums">{numeric}</span>
                                        <span className="text-xs text-neutral-500">{friendly}</span>
                                        {isToday && <Badge tone="info">Today</Badge>}
                                    </div>
                                    <Button variant="tertiary" icon="plus" onClick={() => addForDay(day.date)}>
                                        Add
                                    </Button>
                                </div>
                                <Table>
                                    <Table.Body>
                                        {day.entries.map((entry) => (
                                            <Table.Row key={entry.id}>
                                                <Table.Cell>
                                                    <div className="flex flex-col">
                                                        <span className="text-neutral-900">{entry.label}</span>
                                                        {entry.note && (
                                                            <span className="text-xs text-neutral-500">
                                                                {entry.note}
                                                            </span>
                                                        )}
                                                    </div>
                                                </Table.Cell>
                                                <Table.Cell>
                                                    <div className="text-right font-medium text-neutral-900 tabular-nums">
                                                        {formatDH(entry.amount)}
                                                    </div>
                                                </Table.Cell>
                                                <Table.Cell>
                                                    <div className="flex justify-end gap-1">
                                                        <Button
                                                            variant="tertiary"
                                                            icon="edit"
                                                            accessibilityLabel={`Edit ${entry.label}`}
                                                            onClick={() =>
                                                                setEditing({
                                                                    entry,
                                                                    key: (editing?.key ?? 0) + 1,
                                                                })
                                                            }
                                                        />
                                                        <Button
                                                            variant="tertiary"
                                                            icon="delete"
                                                            tone="critical"
                                                            accessibilityLabel={`Delete ${entry.label}`}
                                                            loading={deletingId === entry.id}
                                                            onClick={() => removeEntry(entry)}
                                                        />
                                                    </div>
                                                </Table.Cell>
                                            </Table.Row>
                                        ))}
                                        <Table.Row>
                                            <Table.Cell>
                                                <span className="font-semibold text-neutral-900">Total</span>
                                            </Table.Cell>
                                            <Table.Cell>
                                                <div className="text-right font-semibold text-neutral-900 tabular-nums">
                                                    {formatDH(day.total)}
                                                </div>
                                            </Table.Cell>
                                            <Table.Cell />
                                        </Table.Row>
                                    </Table.Body>
                                </Table>
                            </Card>
                        );
                    })
                )}
            </div>

            {editing && (
                <EditPersonalExpenseModal
                    key={editing.key}
                    entry={editing.entry}
                    open
                    onClose={() => setEditing(null)}
                />
            )}
        </Page>
    );
}

function EditPersonalExpenseModal({
    entry,
    open,
    onClose,
}: {
    entry: PersonalExpense;
    open: boolean;
    onClose: () => void;
}) {
    const labelRef = useDialogFocus(open);
    const form = useForm({
        date: entry.date,
        label: entry.label,
        amount: (entry.amount / 100).toFixed(2),
        note: entry.note ?? '',
    });

    function save() {
        const cents = parseAmount(form.data.amount);
        if (!form.data.label.trim() || !cents || cents <= 0) return;

        form.transform((data) => ({
            date: data.date,
            label: data.label.trim(),
            amount: cents,
            note: data.note.trim() || null,
        }));
        form.patch(`/expenses/personal/${entry.id}`, {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    function destroy() {
        router.delete(`/expenses/personal/${entry.id}`, {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    const parsed = parseAmount(form.data.amount);
    const valid = form.data.label.trim().length > 0 && !!parsed && parsed > 0;

    return (
        <Modal
            heading="Edit personal expense"
            open={open}
            onClose={onClose}
            primaryAction={{ content: 'Save', loading: form.processing, disabled: !valid, onAction: save }}
            secondaryActions={[
                { content: 'Cancel', onAction: onClose },
                { content: 'Delete', destructive: true, onAction: destroy },
            ]}
        >
            <Form processing={form.processing} onSubmit={save}>
                <FormLayout.Group>
                    <div className="flex flex-col gap-1">
                        <label htmlFor="edit-personal-date" className="text-[13px] font-medium text-neutral-700">
                            Date
                        </label>
                        <input
                            id="edit-personal-date"
                            type="date"
                            value={form.data.date}
                            onChange={(e) => form.setData('date', e.target.value)}
                            className="h-8 rounded-lg border border-neutral-300 bg-white px-2.5 text-[13px] text-neutral-900 shadow-xs outline-none focus:border-neutral-500"
                        />
                    </div>
                    <AmountField
                        label="Amount"
                        currency="DH"
                        value={form.data.amount}
                        onChange={(value) => form.setData('amount', value)}
                        error={form.errors.amount}
                    />
                </FormLayout.Group>
                <TextField
                    ref={labelRef}
                    label="Label"
                    value={form.data.label}
                    onChange={(value) => form.setData('label', value)}
                    error={form.errors.label}
                    maxLength={100}
                    autoComplete="off"
                    required
                />
                <TextField
                    label="Note (optional)"
                    value={form.data.note}
                    onChange={(value) => form.setData('note', value)}
                    error={form.errors.note}
                    maxLength={500}
                    autoComplete="off"
                />
            </Form>
        </Modal>
    );
}
