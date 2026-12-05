import { Divider, Text } from '@xco-agency/corex-ui';
import type { ReactNode } from 'react';

import {
    type ElectricityCalculation,
    formatDH,
    formatKWh,
    formatPercent,
    formatRate,
    type HouseholdSource,
} from '@/lib/electricity';

interface Props {
    calculation: ElectricityCalculation;
    accountName: string;
}

/** The receipt line by line, like the console shows it. */
export function ElectricityBreakdown({ calculation: c, accountName }: Props) {
    const tariff = c.tariff;

    return (
        <div className="flex flex-col gap-3 text-[13px] leading-5">
            <div className="flex items-end justify-between gap-3">
                <div>
                    <Text color="subdued">{accountName} owes</Text>
                    <p className="text-3xl font-semibold tracking-tight text-neutral-950 tabular-nums">
                        {formatDH(c.total)}
                    </p>
                </div>
                <Text color="subdued">
                    {formatKWh(c.consumption)} in {c.days} days
                </Text>
            </div>
            <p className="text-neutral-600">
                The household used {formatKWh(c.household)}
                {c.household_source ? ', worked out from its bill' : ''}, which reaches {c.tranche_label}.{' '}
                {c.selective
                    ? `It's selective, so all of ${accountName}'s kWh are priced at its rate.`
                    : `It's progressive, so ${accountName}'s kWh are priced tranche by tranche.`}
            </p>
            {c.household_source && <HouseholdBill source={c.household_source} />}
            <Divider />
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
                    <Text color="subdued">
                        {formatPercent(c.fixed.share)} of the household's {formatDH(c.fixed.household)} TTC
                    </Text>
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
            <Divider />
            <Row label="HT (with the TPPAN)" amount={c.ht} />
            <Row label={`VAT ${formatPercent(tariff.vat_rate)}`} amount={c.vat} />
            <Row label="TTC" amount={c.ttc} />
            <div className="flex justify-between gap-3 font-semibold text-neutral-950">
                <span>Total due</span>
                <span className="tabular-nums">{formatDH(c.total)}</span>
            </div>
            <Text color="subdued">
                Tariff {tariff.version || 'custom'}, with thresholds for {tariff.day_basis} days that follow the days of
                the month.
            </Text>
        </div>
    );
}

/** The household's bill that its consumption was found from, with what's left when no consumption matches it. */
function HouseholdBill({ source }: { source: HouseholdSource }) {
    return (
        <Section heading="Household bill">
            <Row label="Bill typed in (TTC)" amount={source.bill} />
            <Row label="Energy" detail="Without VAT" amount={source.energy} />
            <Row label="Fixed fees" detail="Without VAT" amount={source.fees} />
            <Row label="TPPAN" detail="Without VAT" amount={source.tppan} />
            <Row label="VAT" amount={source.vat} />
            {source.exact ? (
                <Text color="subdued">The consumption matches the bill to the cent.</Text>
            ) : (
                <p className="text-amber-700">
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
        <section className="flex flex-col gap-1">
            <h3 className="font-medium text-neutral-950">{heading}</h3>
            {children}
        </section>
    );
}

function Row({ label, detail, amount }: { label: string; detail?: string; amount: number }) {
    return (
        <div className="flex justify-between gap-3">
            <div className="min-w-0">
                <p className="text-neutral-800">{label}</p>
                {detail && <p className="text-neutral-500">{detail}</p>}
            </div>
            <span className="shrink-0 tabular-nums">{formatDH(amount)}</span>
        </div>
    );
}
