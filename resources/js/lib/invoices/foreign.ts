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
    { variable: 'customer.address', label: 'Adresse :' },
    { variable: 'customer.identifier', label: 'Identifiants :' },
    { variable: 'customer.vat_number', label: 'N° TVA :' },
    { variable: 'customer.siret', label: 'SIRET :' },
] as const;

/** Under the name of the customer, they're secondary: small, close together, and the size is a setting of the design. */
const smallDetails = (layout: Layout) => {
    const size = Number(layout.settings.detailsSize) || 11;

    return { size, headingSize: size, lineHeight: 125, sameLine: true, icon: '' };
};

const isInEuros = ({ currency }: Invoice) => currency === 'EUR';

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

/**
 * Adds what is missing from a design for an invoice in euros: the address, the identifiers and the VAT number of the
 * customer, and the mention about the VAT. The design stays as the user made it, and invoices in dirhams don't change.
 */
export function withForeignMentions(layout: Layout, invoice: Invoice): Layout {
    if (!isInEuros(invoice)) return layout;

    let result = layout;

    // They follow the block that has the number of the customer, which they join, or else the customer's name...
    const identifier = find(
        result,
        (block) => block.type === 'text' && textOf(block).includes('{{customer.identifier}}'),
    );
    const anchor =
        identifier ?? find(result, (block) => block.type === 'text' && textOf(block).includes('{{customer.name}}'));

    const missing = customerDetails.filter(({ variable }) => !says(result, `{{${variable}}}`));
    // The number of the customer is in its own block already, and is only made smaller...
    const lines = missing.map(({ variable, label }) =>
        variable === 'customer.identifier' ? `{{${variable}}}` : `${label} {{${variable}}}`,
    );

    if (identifier) {
        const { part, index, block } = identifier;
        const joined = {
            ...block,
            settings: { ...block.settings, ...smallDetails(layout), text: [textOf(block), ...lines].join('\n') },
        };

        result = { ...result, [part]: result[part].toSpliced(index, 1, joined) };
    } else if (lines.length > 0) {
        const details = createBlock('text', {
            ...anchor?.block.settings,
            ...smallDetails(layout),
            heading: '',
            text: lines.join('\n'),
        });
        const at = anchor ? { part: anchor.part, index: anchor.index + 1 } : { part: 'body' as Part, index: 0 };

        result = { ...result, [at.part]: result[at.part].toSpliced(at.index, 0, details) };
    }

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
                size: 12,
                lineHeight: 140,
                sameLine: true,
            }),
        );
    }

    return result;
}
