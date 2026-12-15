import type { IconType } from '@xco-agency/corex-ui';

export type Settings = Record<string, string | number | boolean>;

export interface Option {
    label: string;
    value: string;
}

export type Field = {
    key: string;
    label: string;
    /** Without it, the field is always shown. */
    when?: (settings: Settings) => boolean;
} & (
    | { type: 'text'; variables?: boolean; multiline?: boolean; placeholder?: string }
    | { type: 'range'; min: number; max: number; step?: number; unit: string }
    /** Holds a color, "accent" for the one of the design, or nothing. */
    | { type: 'color'; without: string }
    | { type: 'select'; options: Option[] }
    /** Holds the path of an image that's uploaded. */
    | { type: 'image' }
    | { type: 'align' }
    | { type: 'toggle' }
);

export interface FieldGroup {
    heading: string;
    fields: Field[];
}

interface Definition<S extends Settings> {
    label: string;
    icon: IconType;
    defaults: S;
    groups: FieldGroup[];
    /** Takes no room, and lies over the block before it. */
    floats?: boolean;
}

export function isPlaced(settings: Settings) {
    return settings.placed === true;
}

function isInFlow(settings: Settings) {
    return !isPlaced(settings);
}

const define = <S extends Settings>(definition: Definition<S>) => definition;

const weights: Option[] = [
    { label: 'Regular', value: '400' },
    { label: 'Medium', value: '500' },
    { label: 'Semibold', value: '600' },
    { label: 'Bold', value: '700' },
];

const size = (key: string, label = 'Size', max = 72): Field => ({ key, label, type: 'range', min: 8, max, unit: 'px' });
const weight = (key: string): Field => ({ key, label: 'Weight', type: 'select', options: weights });
const color = (key: string, label = 'Color'): Field => ({ key, label, type: 'color', without: 'Text color' });
const background = (key: string): Field => ({ key, label: 'Background', type: 'color', without: 'None' });
const uppercase = (key: string): Field => ({ key, label: 'Uppercase', type: 'toggle' });
const rounded = (key: string): Field => ({ key, label: 'Rounded', type: 'range', min: 0, max: 48, unit: 'px' });

const placement = { align: 'left', width: '12', atEnd: false };
/** What every block has around it. */
const box = { boxBackground: '', boxBorder: '', padding: 0, radius: 0 };
const boxGroup: FieldGroup = {
    heading: 'Box',
    fields: [
        background('boxBackground'),
        { key: 'boxBorder', label: 'Border', type: 'color', without: 'None' },
        { key: 'padding', label: 'Padding', type: 'range', min: 0, max: 64, unit: 'px' },
        rounded('radius'),
    ],
};

const widthGroup: FieldGroup = {
    heading: 'Layout',
    fields: [
        {
            key: 'width',
            label: 'Width',
            type: 'select',
            options: [
                { label: 'Full', value: '12' },
                { label: 'Three quarters', value: '9' },
                { label: 'Two thirds', value: '8' },
                { label: 'Half', value: '6' },
                { label: 'One third', value: '4' },
                { label: 'One quarter', value: '3' },
            ],
        },
        { key: 'atEnd', label: 'Keep at the right', type: 'toggle' },
    ],
};
/**
 * Moves and turns an image away from its place, which dragging it on the paper does too. Once it's placed freely,
 * it leaves the flow of the blocks, and posX and posY are where its top left corner is, in percent of the paper.
 */
const pressed = { placed: false, posX: 0, posY: 0, x: 0, y: 0, rotate: 0 };
const pressedGroup: FieldGroup = {
    heading: 'Position',
    fields: [
        { key: 'placed', label: 'Free position', type: 'toggle' },
        { key: 'posX', label: 'Horizontal', type: 'range', min: 0, max: 100, step: 0.5, unit: '%', when: isPlaced },
        { key: 'posY', label: 'Vertical', type: 'range', min: 0, max: 100, step: 0.5, unit: '%', when: isPlaced },
        { key: 'x', label: 'Horizontal', type: 'range', min: -800, max: 800, unit: 'px', when: isInFlow },
        { key: 'y', label: 'Vertical', type: 'range', min: -800, max: 800, unit: 'px', when: isInFlow },
        { key: 'rotate', label: 'Rotation', type: 'range', min: -180, max: 180, unit: '°' },
    ],
};

const placementGroup: FieldGroup = {
    ...widthGroup,
    fields: [{ key: 'align', label: 'Alignment', type: 'align' }, ...widthGroup.fields],
};

/** A column of the items, with its own name and alignment, which only matter while it's shown. */
const itemsColumn = (key: string, heading: string, show?: string): FieldGroup => {
    const when = show ? (settings: Settings) => settings[show] === true : undefined;
    const toggle: Field[] = show ? [{ key: show, label: 'Show', type: 'toggle' }] : [];

    return {
        heading,
        fields: [
            ...toggle,
            { key, label: 'Name', type: 'text', when },
            { key: `${key}Align`, label: 'Alignment', type: 'align', when },
        ],
    };
};

/** The types of blocks, with the settings that the editor shows for each. */
export const blocks = {
    text: define({
        label: 'Text',
        icon: 'text',
        defaults: {
            heading: '',
            text: '',
            sameLine: false,
            icon: '',
            size: 13,
            weight: '400',
            color: '',
            lineHeight: 150,
            uppercase: false,
            headingSize: 13,
            headingWeight: '600',
            headingColor: '',
            headingUppercase: false,
            ...placement,
            ...box,
        },
        groups: [
            {
                heading: 'Content',
                fields: [
                    { key: 'heading', label: 'Heading', type: 'text', variables: true },
                    { key: 'text', label: 'Text', type: 'text', variables: true, multiline: true },
                    { key: 'sameLine', label: 'On the same line', type: 'toggle' },
                    {
                        key: 'icon',
                        label: 'Icon',
                        type: 'select',
                        options: [
                            { label: 'None', value: '' },
                            { label: 'Phone', value: 'phone' },
                            { label: 'Email', value: 'email' },
                            { label: 'Place', value: 'place' },
                            { label: 'Website', value: 'website' },
                        ],
                    },
                ],
            },
            {
                heading: 'Text',
                fields: [
                    size('size'),
                    weight('weight'),
                    color('color'),
                    { key: 'lineHeight', label: 'Line height', type: 'range', min: 100, max: 220, step: 5, unit: '%' },
                    uppercase('uppercase'),
                ],
            },
            {
                heading: 'Heading',
                fields: [
                    size('headingSize'),
                    weight('headingWeight'),
                    color('headingColor'),
                    uppercase('headingUppercase'),
                ],
            },
            placementGroup,
            boxGroup,
        ],
    }),
    logo: define({
        label: 'Logo',
        icon: 'image',
        defaults: { image: 'organization', height: 56, ...placement, ...box },
        groups: [
            {
                heading: 'Logo',
                fields: [
                    {
                        key: 'image',
                        label: 'Image',
                        type: 'select',
                        options: [
                            { label: 'Your logo', value: 'organization' },
                            { label: 'Auto-entrepreneur', value: 'auto-entrepreneur' },
                        ],
                    },
                    { key: 'height', label: 'Height', type: 'range', min: 16, max: 200, unit: 'px' },
                ],
            },
            placementGroup,
            boxGroup,
        ],
    }),
    items: define({
        label: 'Items',
        icon: 'table',
        defaults: {
            description: 'Description',
            descriptionAlign: 'left',
            showQuantity: true,
            quantity: 'Quantity',
            quantityAlign: 'right',
            showPrice: true,
            price: 'Price',
            priceAlign: 'right',
            amount: 'Amount',
            amountAlign: 'right',
            hideZeroCents: false,
            headerSize: 12,
            headerWeight: '600',
            headerColor: '',
            headerBackground: '#f5f5f5',
            headerRadius: 0,
            size: 13,
            weight: '400',
            color: '',
            spacing: 10,
            lines: 'rows',
            lineAbove: false,
            lineColor: '#e5e5e5',
            ...placement,
            ...box,
        },
        groups: [
            itemsColumn('description', 'Description'),
            itemsColumn('quantity', 'Quantity', 'showQuantity'),
            itemsColumn('price', 'Price', 'showPrice'),
            itemsColumn('amount', 'Amount'),
            {
                heading: 'Header row',
                fields: [
                    size('headerSize', 'Size', 32),
                    weight('headerWeight'),
                    color('headerColor'),
                    background('headerBackground'),
                    rounded('headerRadius'),
                ],
            },
            {
                heading: 'Rows',
                fields: [
                    size('size', 'Size', 32),
                    weight('weight'),
                    color('color'),
                    { key: 'hideZeroCents', label: 'Hide zero cents', type: 'toggle' },
                    { key: 'spacing', label: 'Spacing', type: 'range', min: 2, max: 32, unit: 'px' },
                    {
                        key: 'lines',
                        label: 'Lines',
                        type: 'select',
                        options: [
                            { label: 'Between rows', value: 'rows' },
                            { label: 'Around cells', value: 'grid' },
                            { label: 'Striped rows', value: 'stripes' },
                            { label: 'None', value: 'none' },
                        ],
                    },
                    { key: 'lineAbove', label: 'Line above', type: 'toggle' },
                    { key: 'lineColor', label: 'Line color', type: 'color', without: 'Text color' },
                ],
            },
            boxGroup,
        ],
    }),
    totals: define({
        label: 'Totals',
        icon: 'calculator',
        defaults: {
            showSubtotal: true,
            subtotal: 'Subtotal',
            showTax: false,
            tax: 'Tax',
            total: 'Total',
            size: 13,
            weight: '400',
            color: '',
            totalSize: 16,
            totalWeight: '700',
            totalColor: '',
            totalBackground: '',
            totalRadius: 0,
            lineColor: '#e5e5e5',
            ...placement,
            ...box,
            width: '6',
            atEnd: true,
        },
        groups: [
            {
                heading: 'Content',
                fields: [
                    { key: 'showSubtotal', label: 'Show subtotal', type: 'toggle' },
                    { key: 'subtotal', label: 'Subtotal', type: 'text' },
                    { key: 'showTax', label: 'Show tax', type: 'toggle' },
                    { key: 'tax', label: 'Tax', type: 'text' },
                    { key: 'total', label: 'Total', type: 'text' },
                ],
            },
            { heading: 'Rows', fields: [size('size', 'Size', 32), weight('weight'), color('color')] },
            {
                heading: 'Total',
                fields: [
                    size('totalSize'),
                    weight('totalWeight'),
                    color('totalColor'),
                    background('totalBackground'),
                    rounded('totalRadius'),
                    { key: 'lineColor', label: 'Line color', type: 'color', without: 'None' },
                ],
            },
            widthGroup,
            boxGroup,
        ],
    }),
    signature: define({
        label: 'Signature',
        icon: 'edit',
        defaults: {
            caption: '',
            captionAbove: false,
            height: 64,
            ink: 'blue',
            showLine: true,
            size: 12,
            weight: '400',
            color: '',
            ...pressed,
            ...placement,
            ...box,
            width: '4',
        },
        groups: [
            {
                heading: 'Signature',
                fields: [
                    { key: 'height', label: 'Height', type: 'range', min: 24, max: 160, unit: 'px' },
                    {
                        key: 'ink',
                        label: 'Ink',
                        type: 'select',
                        options: [
                            { label: 'Blue pen', value: 'blue' },
                            { label: 'Black pen', value: 'black' },
                            { label: 'Accent color', value: 'accent' },
                            { label: 'As drawn', value: '' },
                        ],
                    },
                    { key: 'showLine', label: 'Line', type: 'toggle' },
                    { key: 'caption', label: 'Text', type: 'text', variables: true },
                    { key: 'captionAbove', label: 'Text at the top', type: 'toggle' },
                ],
            },
            { heading: 'Text', fields: [size('size', 'Size', 32), weight('weight'), color('color')] },
            { ...pressedGroup, heading: 'Signature position' },
            {
                ...placementGroup,
                fields: placementGroup.fields.map((field) =>
                    field.key === 'width' ? field : { ...field, when: isInFlow },
                ),
            },
            boxGroup,
        ],
    }),
    stamp: define({
        label: 'Stamp',
        icon: 'check-circle',
        defaults: { height: 96, ...pressed, ...box },
        groups: [
            {
                heading: 'Stamp',
                fields: [{ key: 'height', label: 'Height', type: 'range', min: 32, max: 240, unit: 'px' }],
            },
            pressedGroup,
            boxGroup,
        ],
        floats: true,
    }),
    divider: define({
        label: 'Divider',
        icon: 'minus',
        defaults: { thickness: 1, line: 'solid', color: '#e5e5e5', ...placement, ...box },
        groups: [
            {
                heading: 'Line',
                fields: [
                    { key: 'thickness', label: 'Thickness', type: 'range', min: 1, max: 16, unit: 'px' },
                    {
                        key: 'line',
                        label: 'Style',
                        type: 'select',
                        options: [
                            { label: 'Solid', value: 'solid' },
                            { label: 'Dashed', value: 'dashed' },
                            { label: 'Dotted', value: 'dotted' },
                        ],
                    },
                    color('color'),
                ],
            },
            boxGroup,
        ],
    }),
    spacer: define({
        label: 'Space',
        icon: 'arrows-out-horizontal',
        defaults: { height: 24, ...placement, ...box },
        groups: [
            {
                heading: 'Space',
                fields: [{ key: 'height', label: 'Height', type: 'range', min: 4, max: 400, step: 4, unit: 'px' }],
            },
            boxGroup,
        ],
    }),
};

export type BlockType = keyof typeof blocks;

/** The blocks with an image that can be dragged and turned on the paper. */
export const movable: BlockType[] = ['signature', 'stamp'];

export const floats = (type: BlockType) => 'floats' in blocks[type] && blocks[type].floats === true;
export type BlockSettings<T extends BlockType> = (typeof blocks)[T]['defaults'];

/** The settings of the whole design. */
export const paper = {
    defaults: {
        size: 'a4',
        margin: 56,
        background: '#ffffff',
        pattern: '',
        image: '',
        imageSize: 'cover',
        patternOpacity: 100,
        headerBackground: '',
        footerBackground: '',
        font: 'inter',
        color: '#171717',
        accent: '#171717',
        rowGap: 24,
        columnGap: 24,
        locale: 'en-US',
        dates: 'long',
        currency: '',
        detailsSize: 11,
    },
    groups: [
        {
            heading: 'Colors',
            fields: [
                { key: 'color', label: 'Text', type: 'color', without: '' },
                { key: 'accent', label: 'Accent', type: 'color', without: '' },
                { key: 'background', label: 'Paper', type: 'color', without: '' },
                { key: 'headerBackground', label: 'Header', type: 'color', without: 'None' },
                { key: 'footerBackground', label: 'Footer', type: 'color', without: 'None' },
            ],
        },
        {
            heading: 'Background',
            fields: [
                {
                    key: 'pattern',
                    label: 'Show',
                    type: 'select',
                    options: [
                        { label: 'Only the color', value: '' },
                        { label: 'Soft shapes', value: 'shapes' },
                        { label: 'Your own image', value: 'image' },
                    ],
                },
                { key: 'image', label: 'Background image', type: 'image', when: ({ pattern }) => pattern === 'image' },
                {
                    key: 'patternOpacity',
                    label: 'Opacity',
                    type: 'range',
                    min: 0,
                    max: 100,
                    unit: '%',
                    when: ({ pattern }) => pattern !== '',
                },
                {
                    key: 'imageSize',
                    label: 'Size',
                    type: 'select',
                    options: [
                        { label: 'Fill the paper', value: 'cover' },
                        { label: 'Show all of it', value: 'contain' },
                        { label: 'Stretch', value: 'fill' },
                    ],
                    when: ({ pattern }) => pattern === 'image',
                },
            ],
        },
        {
            heading: 'Typography',
            fields: [
                {
                    key: 'font',
                    label: 'Font',
                    type: 'select',
                    options: [
                        { label: 'Inter', value: 'inter' },
                        { label: 'Bricolage Grotesque', value: 'bricolage' },
                        { label: 'Helvetica', value: 'helvetica' },
                        { label: 'Georgia', value: 'georgia' },
                        { label: 'Times', value: 'times' },
                        { label: 'Mono', value: 'mono' },
                    ],
                },
                // The address, SIREN, VAT number and SIRET that an invoice in euros adds under the customer.
                {
                    key: 'detailsSize',
                    label: 'Client details in euros',
                    type: 'range',
                    min: 8,
                    max: 20,
                    unit: 'px',
                },
            ],
        },
        {
            heading: 'Dates and amounts',
            fields: [
                {
                    key: 'locale',
                    label: 'Language',
                    type: 'select',
                    options: [
                        { label: 'English (US)', value: 'en-US' },
                        { label: 'English (UK)', value: 'en-GB' },
                        { label: 'French', value: 'fr-FR' },
                    ],
                },
                {
                    key: 'dates',
                    label: 'Dates',
                    type: 'select',
                    options: [
                        { label: 'Long', value: 'long' },
                        { label: 'Numbers', value: 'numbers' },
                    ],
                },
                { key: 'currency', label: 'Currency', type: 'text', placeholder: 'Standard, or your own like Dhs' },
            ],
        },
        {
            heading: 'Paper',
            fields: [
                {
                    key: 'size',
                    label: 'Size',
                    type: 'select',
                    options: [
                        { label: 'A4', value: 'a4' },
                        { label: 'US Letter', value: 'letter' },
                    ],
                },
                { key: 'margin', label: 'Margin', type: 'range', min: 16, max: 120, step: 4, unit: 'px' },
                { key: 'rowGap', label: 'Space between rows', type: 'range', min: 0, max: 80, step: 4, unit: 'px' },
                {
                    key: 'columnGap',
                    label: 'Space between columns',
                    type: 'range',
                    min: 0,
                    max: 80,
                    step: 4,
                    unit: 'px',
                },
            ],
        },
    ] satisfies FieldGroup[],
};

export type PaperSettings = typeof paper.defaults;

export const paperSizes: Record<string, { width: number; height: number }> = {
    a4: { width: 794, height: 1123 },
    letter: { width: 816, height: 1056 },
};
