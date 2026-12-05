import type { InertiaFormProps } from '@inertiajs/react';
import { Button, Checkbox, FormLayout, Switch, Text, TextField } from '@xco-agency/corex-ui';
import type { ReactNode } from 'react';

import { DecimalField } from '@/components/amount-field';
import {
    type ElectricityTariff,
    electricityCurrency,
    formatDH,
    formatScaled,
    parseScaled,
    scaledOrText,
} from '@/lib/electricity';

/** The tariff as it's typed: kWh, DH and percents. */
export function tariffData(tariff: ElectricityTariff) {
    const text = (value: number | null, places: number) =>
        value === null ? '' : formatScaled(value, places).replaceAll(',', '');

    return {
        version: tariff.version,
        day_basis: String(tariff.day_basis),
        vat_rate: text(tariff.vat_rate, 2),
        tppan_enabled: tariff.tppan_enabled,
        tppan_exempt_up_to: text(tariff.tppan_exempt_up_to, 3),
        tppan_share: text(tariff.tppan_share, 2),
        fee_share: text(tariff.fee_share, 2),
        tranches: tariff.tranches.map((t) => ({
            label: t.label,
            up_to: text(t.up_to, 3),
            rate: text(t.rate, 6),
            selective: t.selective,
        })),
        tppan_bands: tariff.tppan_bands.map((b) => ({ width: text(b.width, 3), rate: text(b.rate, 6) })),
        fixed_fees: tariff.fixed_fees.map((f) => ({ label: f.label, amount: text(f.amount, 2) })),
    };
}

export type TariffData = ReturnType<typeof tariffData>;

/** What the server gets: Wh, millionths of a dirham per kWh, cents and hundredths of a percent. */
export function sentTariff(data: TariffData) {
    const optional = (text: string, places: number) => (text.trim() ? scaledOrText(text, places) : null);

    return {
        version: data.version,
        day_basis: scaledOrText(data.day_basis, 0),
        vat_rate: scaledOrText(data.vat_rate, 2),
        tppan_enabled: data.tppan_enabled,
        tppan_exempt_up_to: scaledOrText(data.tppan_exempt_up_to, 3),
        tppan_share: scaledOrText(data.tppan_share, 2),
        fee_share: scaledOrText(data.fee_share, 2),
        tranches: data.tranches.map((t) => ({ ...t, up_to: optional(t.up_to, 3), rate: scaledOrText(t.rate, 6) })),
        tppan_bands: data.tppan_bands.map((b) => ({ width: optional(b.width, 3), rate: scaledOrText(b.rate, 6) })),
        fixed_fees: data.fixed_fees.map((f) => ({ ...f, amount: scaledOrText(f.amount, 2) })),
    };
}

interface Props<T extends { tariff: TariffData }> {
    form: InertiaFormProps<T>;
}

export function TariffFields<T extends { tariff: TariffData }>({ form }: Props<T>) {
    const tariff = form.data.tariff;
    const errors = form.errors as Record<string, string | undefined>;
    const error = (path: string) => errors[`tariff.${path}`];
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    const set = (change: Partial<TariffData>) => (form.setData as any)('tariff', { ...tariff, ...change });

    const share = parseScaled(tariff.fee_share, 2) ?? 0;
    const vatRate = parseScaled(tariff.vat_rate, 2) ?? 0;
    const half = (amount: number) => Math.round((amount * share) / 10_000);
    const fees = tariff.fixed_fees.reduce(
        (totals, fee) => {
            const ht = parseScaled(fee.amount, 2) ?? 0;
            const vat = Math.round((ht * vatRate) / 10_000);

            return { household: totals.household + ht + vat, share: totals.share + half(ht) + half(vat) };
        },
        { household: 0, share: 0 },
    );

    return (
        <div className="flex flex-col gap-6">
            <FormLayout>
                <FormLayout.Group>
                    <TextField
                        label="Version"
                        value={tariff.version}
                        onChange={(version) => set({ version })}
                        error={error('version')}
                        maxLength={80}
                        autoComplete="off"
                    />
                    <DecimalField
                        label="Days the limits are for"
                        value={tariff.day_basis}
                        onChange={(day_basis) => set({ day_basis })}
                        error={error('day_basis')}
                        details="Longer or shorter months prorate them."
                        required
                    />
                    <DecimalField
                        label="VAT"
                        suffix="%"
                        value={tariff.vat_rate}
                        onChange={(vat_rate) => set({ vat_rate })}
                        error={error('vat_rate')}
                        required
                    />
                </FormLayout.Group>
            </FormLayout>

            <Section
                heading="Tranches"
                details="The household's consumption chooses the tranche. Progressive ones price every part at its own rate, and selective ones price all of the kWh at theirs. The last one has no limit."
            >
                {tariff.tranches.map((tranche, index) => (
                    <div key={index} className="grid grid-cols-[minmax(0,1fr)_7rem_8rem_auto_auto] items-start gap-2">
                        <TextField
                            label="Label"
                            value={tranche.label}
                            onChange={(label) => set({ tranches: replace(tariff.tranches, index, { label }) })}
                            error={error(`tranches.${index}.label`)}
                            autoComplete="off"
                        />
                        <DecimalField
                            label="Up to (kWh)"
                            placeholder="No limit"
                            value={tranche.up_to}
                            onChange={(up_to) => set({ tranches: replace(tariff.tranches, index, { up_to }) })}
                            error={error(`tranches.${index}.up_to`)}
                        />
                        <DecimalField
                            label="DH/kWh HT"
                            value={tranche.rate}
                            onChange={(rate) => set({ tranches: replace(tariff.tranches, index, { rate }) })}
                            error={error(`tranches.${index}.rate`)}
                        />
                        <div className="pt-6">
                            <Checkbox
                                label="Selective"
                                checked={tranche.selective}
                                onChange={(selective) =>
                                    set({ tranches: replace(tariff.tranches, index, { selective }) })
                                }
                                error={error(`tranches.${index}.selective`)}
                            />
                        </div>
                        <RemoveButton
                            disabled={tariff.tranches.length === 1}
                            onClick={() => set({ tranches: tariff.tranches.filter((_, i) => i !== index) })}
                        />
                    </div>
                ))}
                {tariff.tranches.length < 12 && (
                    <AddButton
                        label="Add tranche"
                        onClick={() =>
                            set({ tranches: [...tariff.tranches, { label: '', up_to: '', rate: '', selective: true }] })
                        }
                    />
                )}
            </Section>

            <Section
                heading="TPPAN"
                details="A tax without VAT. Up to the exemption, the household pays none of it. Above it, the household pays it on all of its kWh, band by band, and the receipt has a share of it."
            >
                <div className="flex items-center justify-between gap-3">
                    <Text>Charge the TPPAN</Text>
                    <Switch
                        accessibilityLabel="Charge the TPPAN"
                        checked={tariff.tppan_enabled}
                        onChange={(tppan_enabled: boolean) => set({ tppan_enabled })}
                    />
                </div>
                <FormLayout.Group>
                    <DecimalField
                        label="Exempt up to (kWh)"
                        value={tariff.tppan_exempt_up_to}
                        onChange={(tppan_exempt_up_to) => set({ tppan_exempt_up_to })}
                        error={error('tppan_exempt_up_to')}
                    />
                    <DecimalField
                        label="Share on the receipt"
                        suffix="%"
                        value={tariff.tppan_share}
                        onChange={(tppan_share) => set({ tppan_share })}
                        error={error('tppan_share')}
                        details="The console charges half of the household's TPPAN."
                    />
                </FormLayout.Group>
                {tariff.tppan_bands.map((band, index) => (
                    <div key={index} className="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] items-start gap-2">
                        <DecimalField
                            label="Width (kWh)"
                            placeholder="The rest"
                            value={band.width}
                            onChange={(width) => set({ tppan_bands: replace(tariff.tppan_bands, index, { width }) })}
                            error={error(`tppan_bands.${index}.width`)}
                        />
                        <DecimalField
                            label="DH/kWh"
                            value={band.rate}
                            onChange={(rate) => set({ tppan_bands: replace(tariff.tppan_bands, index, { rate }) })}
                            error={error(`tppan_bands.${index}.rate`)}
                        />
                        <RemoveButton
                            disabled={tariff.tppan_bands.length === 1}
                            onClick={() => set({ tppan_bands: tariff.tppan_bands.filter((_, i) => i !== index) })}
                        />
                    </div>
                ))}
                {tariff.tppan_bands.length < 8 && (
                    <AddButton
                        label="Add band"
                        onClick={() => set({ tppan_bands: [...tariff.tppan_bands, { width: '', rate: '' }] })}
                    />
                )}
            </Section>

            <Section
                heading="Fixed fees"
                details={`Charged every month, with VAT. The receipt has a share of them, like the TPPAN: ${formatDH(fees.share)} TTC of the household's ${formatDH(fees.household)}.`}
            >
                <DecimalField
                    label="Share on the receipt"
                    suffix="%"
                    value={tariff.fee_share}
                    onChange={(fee_share) => set({ fee_share })}
                    error={error('fee_share')}
                    details="The console charges half of the household's fixed fees."
                />
                {tariff.fixed_fees.map((fee, index) => (
                    <div key={index} className="grid grid-cols-[minmax(0,1fr)_9rem_auto] items-start gap-2">
                        <TextField
                            label="Label"
                            value={fee.label}
                            onChange={(label) => set({ fixed_fees: replace(tariff.fixed_fees, index, { label }) })}
                            error={error(`fixed_fees.${index}.label`)}
                            autoComplete="off"
                        />
                        <DecimalField
                            label="HT"
                            prefix={electricityCurrency}
                            value={fee.amount}
                            onChange={(amount) => set({ fixed_fees: replace(tariff.fixed_fees, index, { amount }) })}
                            error={error(`fixed_fees.${index}.amount`)}
                        />
                        <RemoveButton
                            onClick={() => set({ fixed_fees: tariff.fixed_fees.filter((_, i) => i !== index) })}
                        />
                    </div>
                ))}
                {tariff.fixed_fees.length < 12 && (
                    <AddButton
                        label="Add fee"
                        onClick={() => set({ fixed_fees: [...tariff.fixed_fees, { label: '', amount: '' }] })}
                    />
                )}
            </Section>
        </div>
    );
}

function replace<T>(list: T[], index: number, change: Partial<T>) {
    return list.map((item, i) => (i === index ? { ...item, ...change } : item));
}

function Section({ heading, details, children }: { heading: string; details: string; children: ReactNode }) {
    return (
        <section className="flex flex-col gap-3">
            <div>
                <h3 className="text-[13px] font-semibold text-neutral-950">{heading}</h3>
                <Text color="subdued">{details}</Text>
            </div>
            {children}
        </section>
    );
}

function AddButton({ label, onClick }: { label: string; onClick: () => void }) {
    return (
        <div>
            <Button icon="plus" onClick={onClick}>
                {label}
            </Button>
        </div>
    );
}

function RemoveButton({ disabled, onClick }: { disabled?: boolean; onClick: () => void }) {
    return (
        <div className="pt-6">
            <Button
                variant="tertiary"
                icon="delete"
                accessibilityLabel="Remove"
                disabled={disabled}
                onClick={onClick}
            />
        </div>
    );
}
