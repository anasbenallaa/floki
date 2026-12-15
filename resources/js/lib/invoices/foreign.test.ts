import { describe, expect, it } from 'vitest';

import { paper } from '@/lib/invoices/blocks';
import { reverseChargeMention, withForeignCustomer, withForeignMentions } from '@/lib/invoices/foreign';
import { formatMoney, type Invoice } from '@/lib/invoices/invoice';
import { createBlock, type Layout } from '@/lib/invoices/layout';
import { stylesFor } from '@/lib/invoices/presets';
import { fillVariables, type InvoiceOrganization, variablesOf } from '@/lib/invoices/variables';
import { amountInWords } from '@/lib/invoices/words';

const organization: InvoiceOrganization = {
    type: 'self-employed',
    label: 'Anas Benalla',
    logo_path: null,
    signature_path: null,
    stamp_path: null,
    details: [
        { key: 'name', label: 'Name', value: 'Anas Benalla' },
        { key: 'ice', label: 'ICE', value: '003156927000072' },
        { key: 'fiscal_id', label: 'IF', value: '52677543' },
        { key: 'patente', label: 'Patente', value: '17806092' },
    ],
    designs: [],
};

const invoiceIn = (currency: string): Invoice => ({
    number: '2026047',
    proforma: false,
    date: new Date('2026-12-15T00:00'),
    dueDate: new Date('2026-12-15T00:00'),
    currency,
    customer: {
        name: 'V2M COURTAGE',
        identifier: 'SIREN 947790051',
        address: '46 BOULEVARD GENERAL LECLERC\n69400 VILLEFRANCHE-SUR-SAONE\nFrance',
        email: '',
        vatNumber: 'FR47947790051',
        siret: '94779005100033',
    },
    items: [{ description: 'Renouvellement serveur', quantity: 1, price: 60 }],
    taxRate: 0,
});

const designed = (): Layout => {
    const layout = stylesFor('self-employed')[0].create('self-employed');

    // The design of the owner asks for the name and the identifiers, and nothing else of the customer...
    return {
        ...layout,
        body: [
            createBlock('text', { heading: 'Client :', text: '{{customer.name}}' }),
            createBlock('text', { heading: 'Identifiants :', text: '{{customer.identifier}}' }),
            createBlock('signature', {}),
        ],
    };
};

const textOf = (layout: Layout) =>
    layout.body.filter(({ type }) => type === 'text').map(({ settings }) => `${settings.heading} ${settings.text}`);

describe('the signature and the stamp of an invoice in euros', () => {
    const placed = (): Layout => {
        const layout = designed();
        const signature = layout.body.find(({ type }) => type === 'signature')!;

        signature.settings = {
            ...signature.settings,
            placed: true,
            posX: 72,
            posY: 75,
            width: '3',
            caption: 'Signature',
        };
        layout.body.push(createBlock('stamp', { height: 110, placed: true, posX: 70, posY: 77.5, rotate: -8 }));

        return layout;
    };

    it('leaves a design with a signature and a stamp placed alone for an invoice in dirhams', () => {
        const layout = placed();

        expect(withForeignMentions(layout, invoiceIn('MAD'))).toBe(layout);
    });

    it('puts them in the flow, after the mention, which they share a row with, as the invoice has more above them', () => {
        const { body } = withForeignMentions(placed(), invoiceIn('EUR'));
        const rows = body.filter(({ type }) => type !== 'spacer');
        const types = rows.map(({ type }) => type);
        const mention = body.find(({ settings }) => settings.text === reverseChargeMention)!;
        const signature = body.find(({ type }) => type === 'signature')!;
        const stamp = body.find(({ type }) => type === 'stamp')!;

        expect(types.slice(-3)).toEqual(['text', 'signature', 'stamp']);
        expect(rows.at(-3)).toBe(mention);
        expect(signature.settings).toMatchObject({ placed: false, atEnd: true, width: '3' });
        expect(Number(mention.settings.width) + Number(signature.settings.width)).toBe(12);
        expect(mention.settings.size).toBe(11);
        // The stamp is as far from the signature as it was on the paper: 2.5% of the height up, 2% of the width left...
        expect(stamp.settings).toMatchObject({ placed: false, x: Math.round((-2 * 794) / 100), y: 28, rotate: -8 });
    });

    it('leaves room above a stamp that lay higher than the signature', () => {
        const layout = placed();
        const stamp = layout.body.find(({ type }) => type === 'stamp')!;

        stamp.settings = { ...stamp.settings, posY: 65 };

        const { body } = withForeignMentions(layout, invoiceIn('EUR'));
        const mention = body.findIndex(({ settings }) => settings.text === reverseChargeMention);

        expect(body[mention - 1].type).toBe('spacer');
        expect(Number(body[mention - 1].settings.height)).toBeGreaterThan(0);
    });

    it('keeps a signature in the flow where it is, in the row of the mention when it sits at the right', () => {
        const layout = designed();
        const signature = layout.body.at(-1)!;

        signature.settings = { ...signature.settings, atEnd: true, width: '4' };

        const { body } = withForeignMentions(layout, invoiceIn('EUR'));

        expect(body.at(-1)).toBe(signature);
        expect(body.at(-2)?.settings).toMatchObject({ text: reverseChargeMention, width: '8' });
    });

    it('settles a stamp that is placed, with a signature that is not, after the signature', () => {
        const layout = designed();

        layout.body.unshift(createBlock('stamp', { height: 96, placed: true, posX: 50, posY: 50 }));

        const { body } = withForeignMentions(layout, invoiceIn('EUR'));

        expect(body.at(-1)?.type).toBe('stamp');
        expect(body.at(-1)?.settings.placed).toBe(false);
        expect(body.at(-2)?.type).toBe('signature');
    });
});

describe('the customer of an invoice in euros', () => {
    it('has the SIRET as its identifier, and the SIREN when there is none', () => {
        const invoice = invoiceIn('EUR');
        const withoutSiret = { ...invoice, customer: { ...invoice.customer, siret: '' } };

        expect(withForeignCustomer(invoice).customer.identifier).toBe('SIRET 94779005100033');
        expect(withForeignCustomer(withoutSiret).customer.identifier).toBe('SIREN 947790051');
    });

    it('has an address of two lines: the street, then the postal code, the city and the country', () => {
        const invoice = invoiceIn('EUR');
        const long = {
            ...invoice,
            customer: { ...invoice.customer, address: '12 rue Nationale\nBâtiment B\n69400 VILLEFRANCHE\nFrance' },
        };

        expect(withForeignCustomer(invoice).customer.address).toBe(
            '46 BOULEVARD GENERAL LECLERC\n69400 VILLEFRANCHE-SUR-SAONE, France',
        );
        expect(withForeignCustomer(long).customer.address).toBe(
            '12 rue Nationale, Bâtiment B\n69400 VILLEFRANCHE, France',
        );
    });

    it('leaves an invoice in dirhams alone', () => {
        const invoice = invoiceIn('MAD');

        expect(withForeignCustomer(invoice)).toBe(invoice);
    });
});

describe('euros in words', () => {
    it('spells them in French', () => {
        expect(amountInWords(60, 'EUR', 'fr-FR')).toBe('soixante euros');
        expect(amountInWords(1, 'EUR', 'fr-FR')).toBe('un euro');
        expect(amountInWords(1250.5, 'EUR', 'fr-FR')).toBe('mille deux cent cinquante euros et cinquante centimes');
    });

    it('still spells dirhams', () => {
        expect(amountInWords(1250, 'MAD', 'fr-FR')).toBe('mille deux cent cinquante dirhams');
    });
});

describe('money in euros', () => {
    const format = { locale: 'fr-FR', dates: 'numbers', currency: 'Dhs' } as const;

    it('is in euros even when the design writes Dhs', () => {
        expect(formatMoney(60, invoiceIn('EUR'), format)).toBe('60,00\u00a0€');
    });

    it('stays in dirhams for the other invoices', () => {
        expect(formatMoney(1250, invoiceIn('MAD'), format)).toBe('1\u00a0250,00\u00a0Dhs');
    });
});

describe('the mentions of an invoice in euros', () => {
    it('leaves a design alone for an invoice in dirhams', () => {
        const layout = designed();

        expect(withForeignMentions(layout, invoiceIn('MAD'))).toBe(layout);
    });

    it('adds the address, the VAT number and the mention about the VAT', () => {
        const invoice = invoiceIn('EUR');
        const layout = withForeignMentions(designed(), invoice);
        const filled = fillVariables(textOf(layout).join('\n'), variablesOf(organization, invoice, layout));

        expect(filled).toContain('V2M COURTAGE');
        expect(filled).toContain('SIREN 947790051');
        expect(filled).toContain('46 BOULEVARD GENERAL LECLERC');
        expect(filled).toContain('69400 VILLEFRANCHE-SUR-SAONE');
        expect(filled).toContain('N° TVA : FR47947790051');
        expect(filled).not.toContain('intracommunautaire');
        // The SIRET is the identifier, and has no line of its own...
        expect(filled).not.toContain('SIRET :');
        expect(filled).toContain('Autoliquidation');
        expect(reverseChargeMention).toContain('art. 91-II-3°');
        // The mention comes before the signature...
        expect(layout.body.at(-1)?.type).toBe('signature');
    });

    it('writes the details as big as the name of the customer, with the number of the customer', () => {
        const before = designed();
        const layout = withForeignMentions(before, invoiceIn('EUR'));
        const identifiers = layout.body.find(({ settings }) =>
            String(settings.text).includes('{{customer.identifier}}'),
        )!;
        const name = layout.body.find(({ settings }) => settings.text === '{{customer.name}}')!;

        expect(identifiers.settings.size).toBe(16);
        expect(identifiers.settings.headingSize).toBe(16);
        // The address and the VAT number follow as lines of their own, with the same look, and not the SIRET...
        const texts = layout.body.filter(({ type }) => type === 'text');

        expect(texts.slice(0, 4).map(({ settings }) => settings.text)).toEqual([
            '{{customer.name}}',
            '{{customer.identifier}}',
            '{{customer.address}}',
            '{{customer.vat_number}}',
        ]);
        expect(texts.slice(1, 4).map(({ settings }) => [settings.size, settings.headingSize])).toEqual([
            [16, 16],
            [16, 16],
            [16, 16],
        ]);
        expect(texts.slice(2, 4).map(({ settings }) => settings.heading)).toEqual(['Adresse :', 'N° TVA :']);
        // The name of the customer stays as it was...
        expect(name).toEqual(before.body[0]);
    });

    it('takes the size of the details from the design, which is the size of the name unless it says otherwise', () => {
        const bigger = designed();
        bigger.settings = { ...bigger.settings, detailsSize: 15 };
        const identifiersOf = (layout: Layout) =>
            layout.body.find(({ settings }) => String(settings.text).includes('{{customer.identifier}}'))!.settings;

        expect(identifiersOf(withForeignMentions(designed(), invoiceIn('EUR'))).size).toBe(16);
        expect(identifiersOf(withForeignMentions(bigger, invoiceIn('EUR'))).size).toBe(15);
        expect(identifiersOf(withForeignMentions(bigger, invoiceIn('EUR'))).headingSize).toBe(15);
        // A design that was saved before the setting has the default one...
        expect(paper.defaults.detailsSize).toBe(16);
        // Invoices in dirhams don't use it...
        expect(withForeignMentions(bigger, invoiceIn('MAD'))).toBe(bigger);
    });

    it('adds nothing twice', () => {
        const invoice = invoiceIn('EUR');
        const once = withForeignMentions(designed(), invoice);

        expect(withForeignMentions(once, invoice).body).toHaveLength(once.body.length);
    });

    it('says the total in euros', () => {
        const invoice = invoiceIn('EUR');
        const layout = withForeignMentions(designed(), invoice);
        const filled = fillVariables(
            '{{invoice.total_in_words}} {{invoice.total}}',
            variablesOf(organization, invoice, layout),
        );

        expect(filled).toBe('soixante euros 60,00\u00a0€');
    });
});
