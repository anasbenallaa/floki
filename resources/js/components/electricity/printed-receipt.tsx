import { type ReactNode, forwardRef } from 'react';

import { formatDate } from '@/lib/dates';
import {
    type ElectricityCalculation,
    type ElectricityStatement,
    formatDH,
    formatKWh,
    formatPercent,
    formatRate,
    formatScaled,
    type HouseholdSource,
    monthLabel,
} from '@/lib/electricity';

/** The ticket is this wide. Its height follows the content. */
export const electricityReceiptWidthMm = 80;

/** Page size that matches the ticket, with a little slack so the last line isn't clipped. */
export function receiptPageSize(element: HTMLElement) {
    const { width, height } = element.getBoundingClientRect();
    if (width === 0) return `${electricityReceiptWidthMm}mm auto`;

    const heightMm = (height / width) * electricityReceiptWidthMm + 0.5;

    return `${electricityReceiptWidthMm}mm ${heightMm.toFixed(2)}mm`;
}

export interface ElectricityReceiptProps {
    calculation: ElectricityCalculation;
    accountName: string;
    month: { year: number; month: number };
    reference?: string;
    previousIndex: number;
    currentIndex: number;
    previousReadOn: string;
    readOn: string;
    paidOn?: string | null;
}

export function receiptFromStatement(statement: ElectricityStatement, accountName: string): ElectricityReceiptProps {
    return {
        calculation: statement.calculation,
        accountName,
        month: statement,
        reference: statement.reference,
        previousIndex: statement.previous_index,
        currentIndex: statement.current_index,
        previousReadOn: statement.previous_read_on,
        readOn: statement.read_on,
        paidOn: statement.paid_on,
    };
}

export function receiptFileName(reference: string) {
    return `receipt-${reference}`;
}

/** Confirmed or paid receipts can be downloaded. Drafts cannot, until they are. */
export function canDownloadElectricityReceipt(statement: Pick<ElectricityStatement, 'status' | 'paid_on'>) {
    return statement.status === 'confirmed' || statement.paid_on != null;
}

/** The compact receipt that is printed and saved as a PDF. */
export const ElectricityPrintedReceipt = forwardRef<HTMLDivElement, ElectricityReceiptProps>(
    function ElectricityPrintedReceipt(
        { calculation: c, accountName, month, reference, previousIndex, currentIndex, previousReadOn, readOn, paidOn },
        ref,
    ) {
        const tariff = c.tariff;

        return (
            <div ref={ref} className="electricity-receipt box-border bg-white text-[10px] leading-[1.4] text-black">
                <h1 className="m-0 text-[13px] leading-[1.25] font-semibold tracking-tight">Electricity receipt</h1>
                {reference && <p className="mt-0.5 mb-0 font-mono text-[11px] tabular-nums">{reference}</p>}
                <p className="mt-0 mb-0">{monthLabel(month)}</p>

                <dl className="mt-3 mb-0 grid grid-cols-[1fr_auto] gap-x-3 gap-y-0.5">
                    <dt>Period</dt>
                    <dd className="m-0 text-right tabular-nums">
                        {formatDate(previousReadOn)} – {formatDate(readOn)}
                    </dd>
                    <dt>Previous index</dt>
                    <dd className="m-0 text-right tabular-nums">{formatScaled(previousIndex, 3)} kWh</dd>
                    <dt>New index</dt>
                    <dd className="m-0 text-right tabular-nums">{formatScaled(currentIndex, 3)} kWh</dd>
                    <dt>{accountName}&apos;s consumption</dt>
                    <dd className="m-0 text-right tabular-nums">{formatKWh(c.consumption)}</dd>
                    <dt>Household</dt>
                    <dd className="m-0 text-right tabular-nums">{formatKWh(c.household)}</dd>
                    <dt>Days</dt>
                    <dd className="m-0 text-right tabular-nums">{c.days}</dd>
                </dl>

                <div className="mt-3 flex items-end justify-between gap-2 border-t border-black pt-2">
                    <div>
                        <p className="m-0">{accountName} owes</p>
                        <p className="m-0 text-[16px] leading-tight font-semibold tabular-nums">{formatDH(c.total)}</p>
                    </div>
                    {paidOn && <p className="m-0">Paid {formatDate(paidOn)}</p>}
                </div>

                <p className="mt-2 mb-0">
                    The household used {formatKWh(c.household)}
                    {c.household_source ? ', worked out from its bill' : ''}, which reaches {c.tranche_label}.{' '}
                    {c.selective
                        ? `It's selective, so all of ${accountName}'s kWh are priced at its rate.`
                        : `It's progressive, so ${accountName}'s kWh are priced tranche by tranche.`}
                </p>

                {c.household_source && <HouseholdBill source={c.household_source} />}

                <Section heading="Energy">
                    {c.energy.length === 0 && <Row label="No consumption" amount={0} />}
                    {c.energy.map((line, index) => (
                        <Row
                            key={index}
                            label={line.label}
                            detail={`${formatKWh(line.quantity)} × ${formatRate(line.rate)}`}
                            amount={line.ttc}
                        />
                    ))}
                </Section>

                <Section heading="Fixed fees">
                    {c.fees.map((fee, index) => (
                        <Row key={index} label={fee.label} detail={`${formatDH(fee.ht)} + VAT`} amount={fee.ttc} />
                    ))}
                    {c.fixed && c.fixed.household > 0 && (
                        <p className="mt-0.5 mb-0">
                            {formatPercent(c.fixed.share)} of the household&apos;s {formatDH(c.fixed.household)} TTC
                        </p>
                    )}
                </Section>

                <Section heading="TPPAN">
                    <Row
                        label={tppanLabel(c)}
                        detail={
                            c.tppan.household > 0
                                ? `${formatPercent(c.tppan.share)} of the household's ${formatDH(c.tppan.household)}, without VAT`
                                : undefined
                        }
                        amount={c.tppan.amount}
                    />
                </Section>

                {c.extras.length > 0 && (
                    <Section heading="Extra charges">
                        {c.extras.map((extra, index) => (
                            <Row key={index} label={extra.label} amount={extra.amount} />
                        ))}
                    </Section>
                )}

                <div className="mt-3 border-t border-black pt-2">
                    <Row label="HT (with the TPPAN)" amount={c.ht} />
                    <Row label={`VAT ${formatPercent(tariff.vat_rate)}`} amount={c.vat} />
                    <Row label="TTC" amount={c.ttc} />
                    <div className="mt-1 flex justify-between gap-3 font-semibold">
                        <span>Total due</span>
                        <span className="tabular-nums">{formatDH(c.total)}</span>
                    </div>
                </div>

                <p className="mt-3 mb-0">
                    Tariff {tariff.version || 'custom'}, with thresholds for {tariff.day_basis} days that follow the
                    days of the month.
                </p>
            </div>
        );
    },
);

function HouseholdBill({ source }: { source: HouseholdSource }) {
    return (
        <Section heading="Household bill">
            <Row label="Bill typed in (TTC)" amount={source.bill} />
            <Row label="Energy" detail="Without VAT" amount={source.energy} />
            <Row label="Fixed fees" detail="Without VAT" amount={source.fees} />
            <Row label="TPPAN" detail="Without VAT" amount={source.tppan} />
            <Row label="VAT" amount={source.vat} />
            {source.exact ? (
                <p className="mt-0.5 mb-0">The consumption matches the bill to the cent.</p>
            ) : (
                <p className="mt-0.5 mb-0">
                    No consumption costs exactly {formatDH(source.bill)}. The closest costs {formatDH(source.computed)},
                    which is {formatDH(Math.abs(source.difference))} {source.difference > 0 ? 'less' : 'more'}.
                </p>
            )}
        </Section>
    );
}

function tppanLabel({ tppan }: ElectricityCalculation) {
    if (!tppan.enabled) return 'Off';
    if (tppan.exempt) return 'Exempt';

    return 'Share of the household';
}

function Section({ heading, children }: { heading: string; children: ReactNode }) {
    return (
        <section className="mt-2.5">
            <h2 className="mt-0 mb-0.5 text-[10px] font-semibold">{heading}</h2>
            {children}
        </section>
    );
}

function Row({ label, detail, amount }: { label: string; detail?: string; amount: number }) {
    return (
        <div className="flex justify-between gap-3">
            <div className="min-w-0">
                <p className="m-0">{label}</p>
                {detail && <p className="m-0 opacity-70">{detail}</p>}
            </div>
            <span className="shrink-0 tabular-nums">{formatDH(amount)}</span>
        </div>
    );
}
