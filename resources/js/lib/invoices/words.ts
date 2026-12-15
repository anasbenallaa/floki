const french = {
    units: 'zéro un deux trois quatre cinq six sept huit neuf dix onze douze treize quatorze quinze seize dix-sept dix-huit dix-neuf'.split(
        ' ',
    ),
    tens: ['', '', 'vingt', 'trente', 'quarante', 'cinquante', 'soixante'],
};

const english = {
    units: 'zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen'.split(
        ' ',
    ),
    tens: ['', '', 'twenty', 'thirty', 'forty', 'fifty', 'sixty', 'seventy', 'eighty', 'ninety'],
};

function frenchWords(number: number): string {
    const { units, tens } = french;
    if (number < 20) return units[number];

    if (number < 100) {
        // 70 is said as 60 and 10, and 90 as 80 and 10...
        const ten = number < 70 ? Math.floor(number / 10) * 10 : number < 80 ? 60 : 80;
        const rest = number - ten;

        if (ten === 80) return rest === 0 ? 'quatre-vingts' : `quatre-vingt-${units[rest]}`;
        if (rest === 0) return tens[ten / 10];

        return rest === 1 || rest === 11 ? `${tens[ten / 10]} et ${units[rest]}` : `${tens[ten / 10]}-${units[rest]}`;
    }

    if (number < 1000) {
        const [hundreds, rest] = divide(number, 100);
        if (hundreds === 1) return join('cent', rest, frenchWords);

        return rest === 0 ? `${units[hundreds]} cents` : join(`${units[hundreds]} cent`, rest, frenchWords);
    }

    if (number < 1_000_000) {
        const [thousands, rest] = divide(number, 1000);
        // Before "mille", "cents" and "vingts" have no s...
        const words = thousands === 1 ? 'mille' : `${frenchWords(thousands).replace(/(cent|vingt)s$/, '$1')} mille`;

        return join(words, rest, frenchWords);
    }

    const [millions, rest] = divide(number, 1_000_000);

    return join(`${frenchWords(millions)} ${millions === 1 ? 'million' : 'millions'}`, rest, frenchWords);
}

function englishWords(number: number): string {
    const { units, tens } = english;
    if (number < 20) return units[number];

    if (number < 100) {
        const [ten, rest] = divide(number, 10);

        return rest === 0 ? tens[ten] : `${tens[ten]}-${units[rest]}`;
    }

    const [size, name] =
        number < 1000 ? [100, 'hundred'] : number < 1_000_000 ? [1000, 'thousand'] : [1_000_000, 'million'];
    const [count, rest] = divide(number, size);

    return join(`${englishWords(count)} ${name}`, rest, englishWords);
}

const divide = (number: number, by: number) => [Math.floor(number / by), number % by];

const join = (words: string, rest: number, spell: (number: number) => string) =>
    rest === 0 ? words : `${words} ${spell(rest)}`;

/** One and more of a currency, and of its hundredths. They're the same in French and English. */
const currencies: Record<string, [[string, string], [string, string]]> = {
    MAD: [
        ['dirham', 'dirhams'],
        ['centime', 'centimes'],
    ],
    USD: [
        ['dollar', 'dollars'],
        ['cent', 'cents'],
    ],
    EUR: [
        ['euro', 'euros'],
        ['centime', 'centimes'],
    ],
};

/** Writes out an amount, like "deux mille cinq cents dirhams". */
export function amountInWords(amount: number, currency: string, locale: string) {
    const isFrench = locale.startsWith('fr');
    const spell = isFrench ? frenchWords : englishWords;
    const plural = new Intl.PluralRules(locale);
    const [whole, hundredths] = divide(Math.round(amount * 100), 100);

    const count = (number: number, [one, more]: [string, string]) => {
        const of = isFrench && number >= 1_000_000 && number % 1_000_000 === 0 ? 'de ' : '';

        return `${spell(number)} ${of}${plural.select(number) === 'one' ? one : more}`;
    };

    const [main, small] = currencies[currency];
    if (hundredths === 0) return count(whole, main);

    return `${count(whole, main)} ${isFrench ? 'et' : 'and'} ${count(hundredths, small)}`;
}
