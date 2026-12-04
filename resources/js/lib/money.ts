/** Amounts are in cents everywhere, apart from what is typed. */
export function sum(amounts: number[]) {
    return amounts.reduce((total, amount) => total + amount, 0);
}

const largest = 1_000_000_000_000_000;

/** Reads amounts like 1,189.50 and 1.189,50 in cents, and no text as zero. Returns null for any other text. */
export function parseAmount(text: string) {
    const [, whole, cents = ''] = text.replace(/[^\d.,]/g, '').match(/^(.*?)(?:[.,](\d{1,2}))?$/)!;
    const digits = whole.replace(/\D/g, '');

    if (!digits && !cents) return /^[\s–—−-]*$/.test(text) ? 0 : null;

    const amount = Number(digits + cents.padEnd(2, '0'));
    if (amount > largest) return null;

    return /^\D*[−-]/.test(text) ? -amount : amount;
}

export function formatAmount(amount: number) {
    return (amount / 100)
        .toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
        .replace('-', '−');
}

/** Writes amounts in a few digits, like MAD 36.4K. */
export function formatShortMoney(amount: number, currency: string) {
    return (amount / 100)
        .toLocaleString('en-US', { style: 'currency', currency, notation: 'compact', maximumSignificantDigits: 3 })
        .replace('-', '−');
}

export function formatMoney(amount: number, currency: string) {
    return (amount / 100).toLocaleString('en-US', { style: 'currency', currency }).replace('-', '−');
}
