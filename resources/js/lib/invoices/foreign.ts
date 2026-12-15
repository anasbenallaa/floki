import { isPlaced, paperSizes } from '@/lib/invoices/blocks';
import type { Invoice } from '@/lib/invoices/invoice';
import { type Block, createBlock, type Layout, type Part, parts } from '@/lib/invoices/layout';

/**
 * What an invoice in euros says that one in dirhams doesn't, for a Moroccan auto-entrepreneur who bills a company in
 * France that has a VAT number. Without VAT on the invoice, it has to say why, and who pays the VAT.
 *
 * - Exemption in Morocco: article 91-II-3° of the Code général des impôts, which exempts, without the right to
 *   deduct, the services of individuals who make 500 000 dirhams a year or less. The code doesn't fix the words.
 * - The customer pays: the service is taxed in France (article 259-1° of the CGI, article 44 of the directive
 *   2006/112/CE), and a customer who has a VAT number in France pays the VAT for a supplier who isn't established in
 *   France (article 283-1, second paragraph, of the CGI, article 196 of the directive). The directive asks the invoice
 *   to say "Autoliquidation" then (article 226, point 11 bis).
 */
export const reverseChargeMention =
    'TVA non applicable : prestataire auto-entrepreneur établi au Maroc, exonéré de TVA (art. 91-II-3° du CGI marocain). Autoliquidation : TVA due par le preneur assujetti en France (art. 283-1, 2e alinéa du CGI ; art. 44 et 196 de la directive 2006/112/CE).';

const mentionHeading = 'Mentions légales :';

/** The details of the customer that a company in France has to find on its invoices. */
const customerDetails = [
    { variable: 'customer.identifier', label: 'Identifiants :' },
    { variable: 'customer.address', label: 'Adresse :' },
    { variable: 'customer.vat_number', label: 'N° TVA :' },
] as const;

/**
 * They look like the name of the customer, which the size of the design is for. The heading is as much bigger than the
 * text as it is for the name, whose block says how.
 */
const detailsOf = (layout: Layout) => {
    const size = Number(layout.settings.detailsSize) || 16;
    const name = find(layout, (block) => block.type === 'text' && textOf(block).includes('{{customer.name}}'));
    const bigger = name ? Number(name.block.settings.headingSize) - Number(name.block.settings.size) : 0;

    return { size, headingSize: size + Math.max(0, bigger || 0), lineHeight: 125, sameLine: true, icon: '' };
};

const isInEuros = ({ currency }: Invoice) => currency === 'EUR';

/**
 * What an invoice in euros says of its customer: the SIRET is the identifier, as it names the establishment (the SIREN
 * stays when there's none), and the address has two lines: the street, then the postal code and the city, and the
 * country.
 */
export function withForeignCustomer(invoice: Invoice): Invoice {
    if (!isInEuros(invoice)) return invoice;

    const { siret, identifier, address } = invoice.customer;
    const lines = address
        .split('\n')
        .map((line) => line.trim())
        .filter(Boolean);
    // The country is the last line, which the invoice adds to the address...
    const [country, city, ...street] = lines.length >= 3 ? lines.toReversed() : [];

    return {
        ...invoice,
        customer: {
            ...invoice.customer,
            identifier: siret ? `SIRET ${siret}` : identifier,
            address: country ? [street.toReversed().join(', '), `${city}, ${country}`].join('\n') : address,
        },
    };
}

const textOf = ({ settings }: Block) => String(settings.text ?? '');

const says = (layout: Layout, text: string) =>
    parts.some((part) =>
        layout[part].some((block) => !block.hidden && block.type === 'text' && textOf(block).includes(text)),
    );

function place(layout: Layout, part: Part, index: number, block: Block): Layout {
    return { ...layout, [part]: layout[part].toSpliced(index, 0, block) };
}

function find(layout: Layout, test: (block: Block) => boolean) {
    for (const part of parts) {
        const index = layout[part].findIndex((block) => !block.hidden && test(block));
        if (index >= 0) return { part, index, block: layout[part][index] };
    }
}

const isVisible = (type: Block['type']) => (block: Block) => !block.hidden && block.type === type;

/** What lies free between the last row of the body and the footer, where a stamp may overhang the signature. */
const freeBelow = 32;

/** What a signature takes of the paper: the text, the line and the room to sign. */
function heightOfSignature({ settings }: Block) {
    const text = String(settings.caption ?? '').trim() ? Number(settings.size) * 1.5 : 0;

    return text + 17 + Number(settings.height);
}

interface Signing {
    layout: Layout;
    /** Room for a stamp that lies above the signature, which goes before the row of the signature. */
    before: Block[];
    /** The signature and the stamp, which share a row with the mention, at the end of the body. */
    signing: Block[];
    /** What is left of the 12 columns of the row for the mention. */
    columns: number;
}

/**
 * A signature and a stamp that are placed freely stay where they are on the paper, whatever the blocks around them
 * do, and an invoice in euros has more above them (the details of the customer, the mention about the VAT), which then
 * run into them. So they take their place in the flow instead: the signature at the right, in the row of the mention,
 * and the stamp over it as it was over the signature, with the room that it needs.
 */
function settleSignature(layout: Layout): Signing {
    const signature = find(layout, isVisible('signature'));
    const stamp = find(layout, isVisible('stamp'));
    if (!signature) return { layout, before: [], signing: [], columns: 12 };

    // A signature that sits in the flow at the right shares its row with the mention before it, as it has the room...
    const { atEnd, width: cells } = signature.block.settings;
    const shared = signature.part === 'body' && atEnd === true && Number(cells) <= 6 ? 12 - Number(cells) : 12;
    const unchanged = { layout, before: [], signing: [], columns: shared };

    const signatureFree = isPlaced(signature.block.settings);
    const stampFree = stamp !== undefined && isPlaced(stamp.block.settings);

    if (!signatureFree && !stampFree) return unchanged;

    const taken = [signatureFree && signature.block.id, stampFree && stamp.block.id];
    const without = (part: Part) => layout[part].filter(({ id }) => !taken.includes(id));
    const base: Layout = { ...layout, header: without('header'), body: without('body'), footer: without('footer') };

    const { width, height } = paperSizes[String(layout.settings.size)] ?? paperSizes.a4;
    const columns = Math.min(Math.max(Number(signature.block.settings.width) || 4, 1), 6);
    const cellWidth = ((width - 2 * Number(layout.settings.margin)) * columns) / 12;
    const signatureHeight = heightOfSignature(signature.block);
    const rowGap = Number(layout.settings.rowGap) || 0;

    const settledSignature = signatureFree
        ? {
              ...signature.block,
              settings: { ...signature.block.settings, placed: false, atEnd: true, width: String(columns) },
          }
        : signature.block;

    const joined: Block[] = [];
    const before: Block[] = [];

    if (stampFree) {
        const { posX, posY, height: size } = stamp.block.settings as Record<string, number>;
        const spot = signature.block.settings as Record<string, number>;
        // As far from the signature as it was on the paper, or in the middle of it when that one wasn't placed...
        const x = signatureFree ? ((posX - spot.posX) * width) / 100 : (cellWidth - size) / 2;
        const y = signatureFree ? ((posY - spot.posY) * height) / 100 : (signatureHeight - size) / 2;
        const over = Math.ceil(-y - rowGap);
        // The last row of the body has some room before the footer, which the stamp may use...
        const under = Math.ceil(y + size - signatureHeight - freeBelow);

        joined.push({
            ...stamp.block,
            settings: { ...stamp.block.settings, placed: false, x: Math.round(x), y: Math.round(y) },
        });
        // The stamp lies over the blocks around the signature, so they leave it room...
        if (under > 0) joined.push(createBlock('spacer', { height: under }));
        if (over > 0) before.push(createBlock('spacer', { height: over }));
    }

    if (!signatureFree) {
        const at = find(base, ({ id }) => id === signature.block.id)!;

        return {
            ...unchanged,
            layout: { ...base, [at.part]: base[at.part].toSpliced(at.index + 1, 0, ...joined) },
        };
    }

    return { layout: base, before, signing: [settledSignature, ...joined], columns: 12 - columns };
}

/**
 * Adds what is missing from a design for an invoice in euros: the address, the identifiers and the VAT number of the
 * customer, and the mention about the VAT. The design stays as the user made it, and invoices in dirhams don't change.
 */
export function withForeignMentions(layout: Layout, invoice: Invoice): Layout {
    if (!isInEuros(invoice)) return layout;

    const { layout: settled, before, signing, columns } = settleSignature(layout);
    let result = settled;

    // They follow the block that has the number of the customer, which they join, or else the customer's name...
    const identifier = find(
        result,
        (block) => block.type === 'text' && textOf(block).includes('{{customer.identifier}}'),
    );
    const anchor =
        identifier ?? find(result, (block) => block.type === 'text' && textOf(block).includes('{{customer.name}}'));

    const missing = customerDetails.filter(({ variable }) => !says(result, `{{${variable}}}`));

    // The number of the customer is in its own block already, which only gets the size of the details...
    if (identifier) {
        const { part, index, block } = identifier;
        const sized = { ...block, settings: { ...block.settings, ...detailsOf(layout) } };

        result = { ...result, [part]: result[part].toSpliced(index, 1, sized) };
    }

    // Each of them is a line of its own, like the one of the number, which is how the name of the customer looks...
    if (missing.length > 0) {
        const details = missing.map(({ variable, label }) =>
            createBlock('text', {
                ...(identifier ?? anchor)?.block.settings,
                ...detailsOf(layout),
                heading: label,
                text: `{{${variable}}}`,
                width: '12',
                atEnd: false,
                align: 'left',
            }),
        );
        const after = find(result, ({ id }) => id === (identifier ?? anchor)?.block.id);
        const at = after ? { part: after.part, index: after.index + 1 } : { part: 'body' as Part, index: 0 };

        result = { ...result, [at.part]: result[at.part].toSpliced(at.index, 0, ...details) };
    }

    result = { ...result, body: [...result.body, ...before] };

    if (!says(result, 'Autoliquidation')) {
        const signature = find(result, (block) => block.type === 'signature');
        const index = signature?.part === 'body' ? signature.index : result.body.length;

        result = place(
            result,
            'body',
            index,
            createBlock('text', {
                heading: mentionHeading,
                headingWeight: '700',
                text: reverseChargeMention,
                size: 11,
                lineHeight: 130,
                sameLine: true,
                width: String(columns),
            }),
        );
    }

    // The signature sits next to the mention, or alone below the rest...
    return { ...result, body: [...result.body, ...signing] };
}
