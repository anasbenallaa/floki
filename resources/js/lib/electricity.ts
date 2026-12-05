/** Electricity counts in Wh (thousandths of a kWh), rates in millionths of a dirham per kWh, and amounts in cents. */

export interface ElectricityTranche {
    label: string;
    /** In Wh, and none for the last tranche. */
    up_to: number | null;
    rate: number;
    /** Prices all of the consumption at its rate once the household reaches it. */
    selective: boolean;
}

export interface TPPANBand {
    width: number | null;
    rate: number;
}

export interface ElectricityFee {
    label: string;
    amount: number;
}

export interface ElectricityExtra {
    label: string;
    amount: number;
}

export interface ElectricityTariff {
    version: string;
    day_basis: number;
    /** In hundredths of a percent. */
    vat_rate: number;
    tppan_enabled: boolean;
    tppan_exempt_up_to: number;
    tppan_share: number;
    /** In hundredths of a percent, like the TPPAN share. */
    fee_share: number;
    tranches: ElectricityTranche[];
    tppan_bands: TPPANBand[];
    fixed_fees: ElectricityFee[];
}

export interface ElectricitySetting {
    account_name: string;
    meter_number: string | null;
    starting_index: number;
    tariff: ElectricityTariff;
}

export interface ElectricityLine {
    label: string;
    quantity: number;
    rate: number;
    ht: number;
    vat: number;
    ttc: number;
}

/** How a household's consumption was worked out from the total of its bill, in cents. */
export interface HouseholdSource {
    bill: number;
    /** What the household pays for the consumption that was found. */
    computed: number;
    /** The bill minus the computed one, which is 0 when the consumption matches it exactly. */
    difference: number;
    exact: boolean;
    /** The parts of the computed bill, where the energy and the fixed fees are without VAT. */
    energy: number;
    fees: number;
    tppan: number;
    vat: number;
}

export type HouseholdMode = 'kwh' | 'bill';

export interface ElectricityCalculation {
    days: number;
    consumption: number;
    household: number;
    /** Missing on receipts from before, and null when the household's consumption was typed in. */
    household_source?: HouseholdSource | null;
    tranche: number;
    tranche_label: string;
    selective: boolean;
    energy: ElectricityLine[];
    fees: ElectricityLine[];
    /** Missing on receipts that were saved before the fees were shared. */
    fixed?: {
        share: number;
        household_ht: number;
        household_vat: number;
        household: number;
        amount: number;
    };
    tppan: {
        enabled: boolean;
        exempt: boolean;
        bands: { quantity: number; rate: number; amount: number }[];
        household: number;
        share: number;
        amount: number;
    };
    extras: ElectricityExtra[];
    ht: number;
    vat: number;
    ttc: number;
    total: number;
    tariff: ElectricityTariff;
}

export interface ElectricityStatement {
    id: number;
    /** The time that the receipt was made, like 20261205164512. */
    reference: string;
    year: number;
    month: number;
    status: 'draft' | 'confirmed';
    account_name: string;
    meter_number: string | null;
    previous_index: number;
    current_index: number;
    household: number;
    household_mode: HouseholdMode;
    /** The total with VAT of the household's bill, in cents, when its consumption was worked out from it. */
    household_bill: number | null;
    previous_read_on: string;
    read_on: string;
    extras: ElectricityExtra[];
    notes: string | null;
    total: number;
    calculation: ElectricityCalculation;
    paid_on: string | null;
    confirmed_at: string | null;
}

export interface ElectricityChain {
    previous: ElectricityStatement | null;
    previous_index: number;
    previous_read_on: string | null;
    following: ElectricityStatement | null;
}

export const electricityCurrency = 'MAD';

export function monthLabel({ year, month }: { year: number; month: number }) {
    return new Date(year, month - 1, 1).toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
}

/** Reads text like 84,7 in a whole number of the smallest unit, or null when it isn't a number. */
export function parseScaled(text: string, places: number) {
    const match = text
        .trim()
        .replace(',', '.')
        .match(new RegExp(`^(\\d{1,15})(?:\\.(\\d{0,${places}}))?$`));
    if (!match) return null;

    return Number(match[1] + (match[2] ?? '').padEnd(places, '0'));
}

/** Writes a whole number of the smallest unit with its decimals, without the zeros at the end. */
export function formatScaled(value: number, places: number, minimum = 0) {
    const digits = String(Math.abs(value)).padStart(places + 1, '0');
    const whole = Number(digits.slice(0, -places)).toLocaleString('en-US');
    let decimals = digits.slice(-places).replace(/0+$/, '');
    decimals = decimals.padEnd(minimum, '0');

    return `${value < 0 ? '−' : ''}${whole}${decimals ? `.${decimals}` : ''}`;
}

export function formatKWh(wh: number) {
    return `${formatScaled(wh, 3)} kWh`;
}

export function formatDH(cents: number) {
    return `${formatScaled(cents, 2, 2)} DH`;
}

export function formatRate(rate: number) {
    return `${formatScaled(rate, 6, 2)} DH/kWh`;
}

export function formatPercent(hundredths: number) {
    return `${formatScaled(hundredths, 2)}%`;
}

/** What is typed is sent as a number when it is one, and as it is otherwise, so the server says what's wrong. */
export function scaledOrText(text: string, places: number) {
    return parseScaled(text, places) ?? (text.trim() ? text : null);
}

/** The days from one date to another, like the server counts them. */
export function daysBetween(from: string, to: string) {
    return Math.round((Date.parse(`${to}T00:00Z`) - Date.parse(`${from}T00:00Z`)) / 86_400_000);
}
