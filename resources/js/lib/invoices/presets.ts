import type { IconType } from '@xco-agency/corex-ui';

import { type BlockType, blocks, paper, type Settings } from '@/lib/invoices/blocks';
import type { OrganizationType } from '@/lib/invoices/invoice';
import { type Block, createBlock, type Layout } from '@/lib/invoices/layout';

interface Preset {
    label: string;
    icon: IconType;
    type: BlockType;
    settings?: Settings;
}

const companyDetails: Record<OrganizationType, string> = {
    llc: '{{company.address}}\n{{company.city}}, {{company.state}} {{company.zip_code}}\nEIN {{company.ein}}',
    'self-employed':
        '{{company.address}}\n{{company.zip_code}} {{company.city}}\nICE {{company.ice}}\nIF {{company.fiscal_id}}',
};

const customerDetails = '{{customer.name}}\n{{customer.address}}\n{{customer.email}}';
const invoiceDetails = '{{invoice.title}} {{invoice.number}}\nIssued {{invoice.date}}\nDue {{invoice.due_date}}';
const invoiceTitle = '{{invoice.title}}';
const paymentDetails = 'Write how you want to be paid, like your bank and account number.';
const anyText = 'Write something here.';

/** What new blocks ask for, which isn't for customers to read. */
export const hints = [paymentDetails, anyText];

const title = (text: string, settings?: Settings): Settings => ({
    text,
    size: 32,
    weight: '700',
    lineHeight: 110,
    ...settings,
});

const basic = (type: BlockType): Preset => ({ label: blocks[type].label, icon: blocks[type].icon, type });

/** What can be added to a design: the types of blocks, and texts that are filled in already. */
export const presetsFor = (organization: OrganizationType): { heading: string; presets: Preset[] }[] => [
    {
        heading: 'Details',
        presets: [
            {
                label: 'Company details',
                icon: 'business-entity',
                type: 'text',
                settings: { heading: '{{company.name}}', text: companyDetails[organization] },
            },
            {
                label: 'Customer details',
                icon: 'person',
                type: 'text',
                settings: { heading: 'Bill to', text: customerDetails },
            },
            { label: 'Invoice details', icon: 'receipt', type: 'text', settings: { text: invoiceDetails } },
            {
                label: 'Payment details',
                icon: 'bank',
                type: 'text',
                settings: { heading: 'Payment', text: paymentDetails },
            },
        ],
    },
    {
        heading: 'Invoice',
        presets: [
            basic('items'),
            basic('totals'),
            basic('signature'),
            // Only the self-employed have a stamp in their settings...
            ...(organization === 'self-employed' ? [basic('stamp')] : []),
        ],
    },
    {
        heading: 'Basic',
        presets: [
            { label: 'Title', icon: 'text-title', type: 'text', settings: title(invoiceTitle) },
            { ...basic('text'), settings: { text: anyText } },
            basic('logo'),
            basic('divider'),
            basic('spacer'),
        ],
    },
];

interface Style {
    name: string;
    /** The only type of organization that it's for. */
    only?: OrganizationType;
    create: (organization: OrganizationType) => Layout;
}

const design = (
    organization: OrganizationType,
    settings: Settings,
    [header, body, footer]: [Block[], Block[], Block[]],
): Layout => ({
    settings: { ...paper.defaults, size: organization === 'llc' ? 'letter' : 'a4', ...settings },
    header,
    body,
    footer,
});

const styles: Style[] = [
    {
        name: 'Morocco',
        only: 'self-employed',
        create: (organization) => {
            const label = { sameLine: true, headingSize: 18, headingWeight: '700', size: 16, weight: '600' };
            const statement = {
                ...label,
                headingSize: 13,
                headingUppercase: true,
                size: 13,
                uppercase: true,
            };
            const contact = { size: 12, width: '4' };

            return design(
                organization,
                {
                    font: 'bricolage',
                    color: '#000000',
                    pattern: 'shapes',
                    footerBackground: '#f5f5f5',
                    margin: 48,
                    rowGap: 8,
                    locale: 'fr-FR',
                    dates: 'numbers',
                    currency: 'Dhs',
                },
                [
                    [
                        createBlock('logo', { image: 'auto-entrepreneur', height: 64, align: 'center' }),
                        createBlock('text', {
                            heading: '{{company.name}}',
                            headingSize: 27,
                            headingWeight: '700',
                            headingUppercase: true,
                            text: '{{company.profession}}',
                            size: 16,
                            weight: '600',
                            lineHeight: 125,
                            width: '8',
                        }),
                        createBlock('text', {
                            heading: invoiceTitle,
                            headingSize: 38,
                            headingWeight: '700',
                            headingUppercase: true,
                            text: 'Numéro {{invoice.number}}',
                            size: 17,
                            weight: '600',
                            lineHeight: 125,
                            width: '4',
                            align: 'right',
                        }),
                    ],
                    [
                        createBlock('spacer', { height: 40 }),
                        createBlock('text', {
                            ...label,
                            heading: 'Client :',
                            text: '{{customer.name}}',
                            width: '8',
                        }),
                        createBlock('text', {
                            ...label,
                            heading: 'Date :',
                            text: '{{invoice.date}}',
                            width: '4',
                            align: 'right',
                        }),
                        createBlock('text', {
                            ...label,
                            heading: 'Identifiants :',
                            text: '{{customer.identifier}}',
                        }),
                        createBlock('spacer', { height: 16 }),
                        createBlock('items', {
                            description: 'Services',
                            quantity: 'Quantité',
                            price: 'Prix unitaire',
                            amount: 'Total',
                            hideZeroCents: true,
                            descriptionAlign: 'center',
                            quantityAlign: 'center',
                            priceAlign: 'center',
                            amountAlign: 'center',
                            headerSize: 15,
                            headerWeight: '700',
                            headerBackground: '',
                            size: 15,
                            weight: '600',
                            spacing: 15,
                            lineAbove: true,
                            lineColor: '',
                        }),
                        createBlock('spacer', { height: 12 }),
                        createBlock('totals', {
                            showSubtotal: false,
                            subtotal: 'Sous-total',
                            tax: 'TVA',
                            totalSize: 22,
                            lineColor: '',
                        }),
                        createBlock('spacer', { height: 12 }),
                        createBlock('text', {
                            ...statement,
                            heading: 'Arrêté la présente facture à la somme de :',
                            text: '{{invoice.total_in_words}}.',
                        }),
                        createBlock('text', {
                            ...statement,
                            heading: 'Mode de paiement :',
                            text: 'Paiement au comptant',
                        }),
                        createBlock('spacer', { height: 64 }),
                        createBlock('text', {
                            heading: 'Note importante :',
                            headingWeight: '700',
                            headingColor: '#64686f',
                            text: "Cette facture couvre uniquement la prestation technique informatique (conseil, hébergement et développement informatique). Le prestataire décline toute responsabilité juridique ou financière quant à l'utilisation finale du site, son contenu, ou la gestion des données par le client.",
                            color: '#64686f',
                            sameLine: true,
                            lineHeight: 140,
                        }),
                        createBlock('spacer', { height: 24 }),
                        createBlock('signature', {
                            caption: 'Signature',
                            captionAbove: true,
                            size: 18,
                            weight: '700',
                            align: 'center',
                            atEnd: true,
                            width: '3',
                        }),
                    ],
                    [
                        createBlock('text', {
                            text: 'IF: {{company.fiscal_id}} - ICE: {{company.ice}} - Patente: {{company.patente}} - C.N.S.S: {{company.cnss}}',
                            size: 12,
                            align: 'center',
                        }),
                        createBlock('text', { ...contact, icon: 'phone', text: '{{company.phone}}' }),
                        createBlock('text', {
                            ...contact,
                            icon: 'email',
                            text: '{{company.email}}',
                            align: 'center',
                        }),
                        createBlock('text', {
                            ...contact,
                            icon: 'place',
                            text: '{{company.address}} {{company.city}}',
                            align: 'right',
                        }),
                    ],
                ],
            );
        },
    },
    {
        name: 'Classic',
        create: (organization) =>
            design(organization, {}, [
                [
                    createBlock('logo', { width: '6' }),
                    createBlock('text', title(invoiceTitle, { width: '6', align: 'right', color: 'accent' })),
                ],
                [
                    createBlock('text', {
                        heading: '{{company.name}}',
                        text: companyDetails[organization],
                        width: '6',
                    }),
                    createBlock('text', { text: invoiceDetails, width: '6', align: 'right' }),
                    createBlock('divider'),
                    createBlock('text', { heading: 'Bill to', text: customerDetails }),
                    createBlock('items'),
                    createBlock('text', { heading: 'Payment', text: paymentDetails, width: '6' }),
                    createBlock('totals'),
                    createBlock('signature', { atEnd: true, align: 'right' }),
                ],
                [
                    createBlock('divider'),
                    createBlock('text', {
                        text: 'Thank you for your business.',
                        size: 11,
                        color: '#737373',
                        align: 'center',
                    }),
                ],
            ]),
    },
    {
        name: 'Modern',
        create: (organization) => {
            const heading = { headingColor: 'accent', headingSize: 11, headingUppercase: true, size: 12, width: '4' };

            return design(organization, { accent: '#1d4ed8', rowGap: 32 }, [
                [
                    createBlock('text', title(invoiceTitle, { size: 44, color: 'accent', width: '8' })),
                    createBlock('logo', { width: '4', align: 'right' }),
                ],
                [
                    createBlock('text', {
                        ...heading,
                        heading: 'From',
                        text: `{{company.name}}\n${companyDetails[organization]}`,
                    }),
                    createBlock('text', { ...heading, heading: 'Bill to', text: customerDetails }),
                    createBlock('text', { ...heading, heading: 'Details', text: invoiceDetails }),
                    createBlock('items', {
                        headerBackground: 'accent',
                        headerColor: '#ffffff',
                        lines: 'stripes',
                        lineColor: '#f5f5f5',
                        spacing: 12,
                    }),
                    createBlock('totals', {
                        totalBackground: 'accent',
                        totalColor: '#ffffff',
                        lineColor: '',
                    }),
                ],
                [
                    createBlock('text', { ...heading, heading: 'Payment', text: paymentDetails, width: '8' }),
                    createBlock('signature', { align: 'right' }),
                ],
            ]);
        },
    },
    {
        name: 'Minimal',
        create: (organization) => {
            const heading = {
                headingColor: '#8a8a8a',
                headingWeight: '400',
                headingSize: 11,
                size: 12,
                lineHeight: 160,
                width: '4',
            };

            return design(organization, { font: 'helvetica', margin: 72, rowGap: 40 }, [
                [
                    createBlock('text', title('{{company.name}}', { size: 18, weight: '600', width: '8' })),
                    createBlock('text', { text: '{{invoice.number}}', size: 18, width: '4', align: 'right' }),
                ],
                [
                    createBlock('text', { ...heading, heading: 'Billed to', text: customerDetails }),
                    createBlock('text', { ...heading, heading: 'Issued', text: '{{invoice.date}}' }),
                    createBlock('text', { ...heading, heading: 'Due', text: '{{invoice.due_date}}' }),
                    createBlock('items', {
                        headerBackground: '',
                        headerColor: '#8a8a8a',
                        headerWeight: '400',
                        headerSize: 11,
                        size: 12,
                        spacing: 12,
                    }),
                    createBlock('totals', { size: 12, totalSize: 18, totalWeight: '600' }),
                ],
                [
                    createBlock('text', {
                        ...heading,
                        heading: 'From',
                        text: companyDetails[organization],
                        width: '6',
                    }),
                    createBlock('text', { ...heading, heading: 'Payment', text: paymentDetails, width: '6' }),
                ],
            ]);
        },
    },
    {
        name: 'Blank',
        create: (organization) =>
            design(organization, {}, [
                [createBlock('text', title(invoiceTitle))],
                [createBlock('items'), createBlock('totals')],
                [],
            ]),
    },
];

/** What a new design can start with. */
export const stylesFor = (organization: OrganizationType) =>
    styles.filter(({ only }) => only === undefined || only === organization);
