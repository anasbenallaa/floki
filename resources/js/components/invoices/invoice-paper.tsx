import '@fontsource-variable/bricolage-grotesque';
import { type CSSProperties, Fragment, type ReactNode } from 'react';

import { TextIcon } from '@/components/invoices/text-icon';
import {
    type BlockSettings,
    type BlockType,
    floats,
    isPlaced,
    type PaperSettings,
    paperSizes,
} from '@/lib/invoices/blocks';
import { amountOf, type Format, formatMoney, type Invoice, subtotalOf, taxOf } from '@/lib/invoices/invoice';
import { type Block, type Layout, type Part, parts } from '@/lib/invoices/layout';
import { fillSample, type InvoiceOrganization, variable, type VariableGroup } from '@/lib/invoices/variables';
import { penBlue } from '@/lib/signature-image';

import autoEntrepreneur from '../../../images/invoices/auto-entrepreneur.webp';
import shapes from '../../../images/invoices/paper-shapes.webp';

const fonts: Record<string, string> = {
    inter: 'var(--font-sans)',
    bricolage: '"Bricolage Grotesque Variable", sans-serif',
    helvetica: 'Helvetica, Arial, sans-serif',
    georgia: 'Georgia, serif',
    times: '"Times New Roman", Times, serif',
    mono: 'ui-monospace, Menlo, Consolas, monospace',
};

const justify: Record<string, string> = { left: 'flex-start', center: 'center', right: 'flex-end' };

interface Props {
    layout: Layout;
    organization: InvoiceOrganization;
    invoice: Invoice;
    variables: VariableGroup[];
    /** Puts the variables into a text. Samples also name the ones that are still empty. */
    fill?: typeof fillSample;
    /** Puts something around a block. Its content is null when there's nothing to show. */
    frame?: (block: Block, content: ReactNode) => ReactNode;
}

/** An invoice in the size of its paper, at 96 pixels per inch. */
export function InvoicePaper({
    layout,
    organization,
    invoice,
    variables,
    fill = fillSample,
    frame = (_, content) => content,
}: Props) {
    const settings = layout.settings as PaperSettings;
    const { width, height } = paperSizes[settings.size];
    const context: Context = {
        organization,
        invoice,
        format: settings,
        fill: (text) => fill(text, variables),
    };

    return (
        <div
            style={
                {
                    '--accent': settings.accent,
                    width,
                    minHeight: height,
                    paddingBlock: settings.margin,
                    gap: settings.rowGap,
                    color: settings.color,
                    backgroundColor: settings.background,
                    fontFamily: fonts[settings.font],
                } as CSSProperties
            }
            data-paper
            className="relative isolate flex flex-col"
        >
            <Pattern {...settings} />
            {parts.map((part) => {
                const { first, cells } = cellsOf(
                    layout[part].filter(({ hidden, settings }) => !hidden && !isPlaced(settings)),
                );
                const float = (block: Block, left = 0) => (
                    <div
                        key={block.id}
                        data-floating={block.id}
                        data-turns
                        style={{ left, transform: turn(block.settings as BlockSettings<'stamp'>) }}
                        className="absolute top-0 z-1"
                    >
                        {frame(block, renderBox(block, context))}
                    </div>
                );

                return (
                    <Fragment key={part}>
                        {part === 'footer' && <InvoiceNote note={invoice.note} margin={settings.margin} />}
                        <div
                            data-part={part}
                            style={{
                                columnGap: settings.columnGap,
                                rowGap: settings.rowGap,
                                paddingInline: settings.margin,
                                ...band(part, settings),
                            }}
                            className={`relative grid grid-cols-12 content-start ${part === 'body' ? 'grow' : ''} ${cells.length + first.length === 0 && part !== 'body' ? 'hidden' : ''}`}
                        >
                            {first.map((block) => float(block, settings.margin))}
                            {cells.map(({ block, floating }) => {
                                const { width, atEnd } = block.settings as BlockSettings<'text'>;

                                return (
                                    <div
                                        key={block.id}
                                        data-block={block.id}
                                        style={{ gridColumn: atEnd ? `span ${width} / -1` : `span ${width}` }}
                                        className="relative min-w-0"
                                    >
                                        {frame(block, renderBox(block, context))}
                                        {floating.map((block) => float(block))}
                                    </div>
                                );
                            })}
                        </div>
                    </Fragment>
                );
            })}
            {parts.flatMap((part) =>
                layout[part]
                    .filter(({ hidden, settings }) => !hidden && isPlaced(settings))
                    .map((block) => {
                        const { posX, posY, width } = block.settings as BlockSettings<'signature'>;

                        return (
                            <div
                                key={block.id}
                                data-placed={block.id}
                                style={{
                                    left: `${posX}%`,
                                    top: `${posY}%`,
                                    // Like the cell that it had in the flow of the blocks...
                                    width: block.type === 'signature' ? placedWidth(width, settings.margin) : undefined,
                                    transform:
                                        block.type === 'stamp'
                                            ? turn(block.settings as BlockSettings<'stamp'>)
                                            : undefined,
                                }}
                                className="absolute z-1"
                            >
                                {frame(block, renderBox(block, context))}
                            </div>
                        );
                    }),
            )}
        </div>
    );
}

/** A note that the user wrote on this invoice, just above the footer. Nothing shows without one. */
function InvoiceNote({ note, margin }: { note?: string | null; margin: number }) {
    const text = note?.trim();
    if (!text) return null;

    return (
        <div data-invoice-note style={{ paddingInline: margin }} className="text-[12px] leading-normal">
            <div className="font-semibold">Note</div>
            <div className="whitespace-pre-line">{text}</div>
        </div>
    );
}

/** The width of a block in the grid of 12 columns, without the gaps between them. */
function placedWidth(columns: string, margin: number) {
    return `calc((100% - ${2 * margin}px) * ${columns} / 12)`;
}

/** Puts each floating block with the one before it, or first in the part when there's none. */
function cellsOf(blocks: Block[]) {
    const first: Block[] = [];
    const cells: { block: Block; floating: Block[] }[] = [];

    for (const block of blocks) {
        if (!floats(block.type)) cells.push({ block, floating: [] });
        else (cells.at(-1)?.floating ?? first).push(block);
    }

    return { first, cells };
}

/** A block that's placed freely is already where it should be, so it only turns. */
function turn({ x, y, rotate, placed }: { x: number; y: number; rotate: number; placed: boolean }) {
    if (placed) return rotate ? `rotate(${rotate}deg)` : undefined;

    return x || y || rotate ? `translate(${x}px, ${y}px) rotate(${rotate}deg)` : undefined;
}

/** Lies between the color of the paper and the blocks, which its opacity leaves alone. */
function Pattern({ pattern, image, imageSize, patternOpacity }: PaperSettings) {
    const source = { shapes, image: image && `/${image}` }[pattern];
    if (!source) return null;

    return (
        <img
            src={source}
            alt=""
            draggable={false}
            style={{
                objectFit: pattern === 'image' ? (imageSize as CSSProperties['objectFit']) : 'fill',
                opacity: patternOpacity / 100,
            }}
            className="absolute inset-0 -z-10 size-full max-w-none"
        />
    );
}

/** The background of the header or the footer, which goes to the edges of the paper. */
function band(part: Part, { margin, headerBackground, footerBackground }: PaperSettings): CSSProperties {
    if (part === 'header' && headerBackground) {
        return {
            background: colorOf(headerBackground),
            marginTop: -margin,
            paddingTop: margin,
            paddingBottom: margin / 2,
        };
    }
    if (part === 'footer' && footerBackground) {
        return { background: colorOf(footerBackground), marginBottom: -margin, paddingBlock: margin / 3 };
    }

    return {};
}

interface Context {
    organization: InvoiceOrganization;
    invoice: Invoice;
    format: Format;
    fill: (text: string) => string;
}

type Renderers = { [T in BlockType]: (settings: BlockSettings<T>, context: Context) => ReactNode };

const renderers: Renderers = {
    text(settings, { fill }) {
        const heading = fill(settings.heading);
        const text = fill(settings.text);
        // A heading like "Phone" says nothing without its value, unlike one that is a value itself...
        if (!text && (!heading || (settings.text && settings.heading.search(variable) < 0))) return null;

        const Line = settings.sameLine ? 'span' : 'div';

        return (
            <div
                style={{ lineHeight: settings.lineHeight / 100, justifyContent: justify[settings.align] }}
                className="flex"
            >
                {settings.icon && (
                    <span style={typography(settings.size, settings.weight, settings.color)} className="pr-[0.5em]">
                        <TextIcon name={settings.icon} />
                    </span>
                )}
                <div className={`min-w-0 whitespace-pre-line ${alignment(settings)}`}>
                    {heading && (
                        <Line
                            style={typography(settings.headingSize, settings.headingWeight, settings.headingColor)}
                            className={settings.headingUppercase ? 'uppercase' : ''}
                        >
                            {heading}
                        </Line>
                    )}
                    {settings.sameLine && heading && text && '\u2002'}
                    {text && (
                        <Line
                            style={typography(settings.size, settings.weight, settings.color)}
                            className={settings.uppercase ? 'uppercase' : ''}
                        >
                            {text}
                        </Line>
                    )}
                </div>
            </div>
        );
    },

    logo({ image, height, align, radius }, { organization }) {
        const source =
            image === 'auto-entrepreneur' ? autoEntrepreneur : organization.logo_path && `/${organization.logo_path}`;
        if (!source) return null;

        return (
            <div style={{ justifyContent: justify[align] }} className="flex">
                <img
                    src={source}
                    alt={image === 'auto-entrepreneur' ? 'Auto-entrepreneur' : organization.label}
                    style={{ height, borderRadius: radius }}
                    className="max-w-full object-contain"
                />
            </div>
        );
    },

    items(settings, { invoice, format }) {
        const { lines, showQuantity, showPrice, hideZeroCents, headerRadius, radius } = settings;
        const line = `1px solid ${colorOf(settings.lineColor) ?? 'currentColor'}`;
        const money = (amount: number) => formatMoney(amount, invoice, format, { hideZeroCents });

        const all: Column[] = [
            {
                heading: settings.description,
                align: settings.descriptionAlign,
                value: ({ description }) => description,
            },
            {
                heading: settings.quantity,
                align: settings.quantityAlign,
                value: ({ quantity }) => quantity.toLocaleString(format.locale),
                hidden: !showQuantity,
            },
            {
                heading: settings.price,
                align: settings.priceAlign,
                value: ({ price }) => money(price),
                hidden: !showPrice,
            },
            { heading: settings.amount, align: settings.amountAlign, value: (item) => money(amountOf(item)) },
        ];
        const columns = all.filter(({ hidden }) => !hidden);

        const cellStyle = (column: number, isLastRow: boolean): CSSProperties => {
            const isNumber = column > 0;
            const { align } = columns[column];
            const space = lines === 'rows' && !settings.headerBackground ? 0 : 10;

            return {
                paddingBlock: settings.spacing,
                paddingLeft: isNumber ? 24 : space,
                paddingRight: isNumber && align === 'center' ? 24 : space,
                textAlign: align as CSSProperties['textAlign'],
                whiteSpace: isNumber ? 'nowrap' : undefined,
                borderLeft: lines === 'grid' && isNumber ? line : undefined,
                borderBottom: lines === 'rows' || (lines === 'grid' && !isLastRow) ? line : undefined,
            };
        };

        const headingStyle = (column: number): CSSProperties => {
            const left = column === 0 ? headerRadius : 0;
            const right = column === columns.length - 1 ? headerRadius : 0;

            return {
                ...cellStyle(column, false),
                background: colorOf(settings.headerBackground),
                borderTop: settings.lineAbove && lines !== 'grid' ? line : undefined,
                borderRadius: `${left}px ${right}px ${right}px ${left}px`,
            };
        };

        return (
            <div
                style={{ border: lines === 'grid' ? line : undefined, borderRadius: radius }}
                className="overflow-hidden"
            >
                <table className="w-full border-separate border-spacing-0 tabular-nums">
                    <thead style={typography(settings.headerSize, settings.headerWeight, settings.headerColor)}>
                        <tr>
                            {columns.map(({ heading }, column) => (
                                <th key={column} style={headingStyle(column)} className="font-[inherit] first:w-full">
                                    {heading}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody style={typography(settings.size, settings.weight, settings.color)}>
                        {invoice.items.map((item, row) => (
                            <tr
                                key={row}
                                style={{
                                    background:
                                        lines === 'stripes' && row % 2 === 1
                                            ? (colorOf(settings.lineColor) ?? 'currentColor')
                                            : undefined,
                                }}
                            >
                                {columns.map(({ value }, column) => (
                                    <td key={column} style={cellStyle(column, row === invoice.items.length - 1)}>
                                        {value(item)}
                                    </td>
                                ))}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        );
    },

    totals(settings, { invoice, format }) {
        const subtotal = subtotalOf(invoice);
        const tax = settings.showTax ? taxOf(invoice) : 0;
        const row = 'flex justify-between gap-6';

        return (
            <div style={typography(settings.size, settings.weight, settings.color)} className="tabular-nums">
                {settings.showSubtotal && (
                    <div className={`${row} px-2.5 py-1`}>
                        <span>{settings.subtotal}</span>
                        <span>{formatMoney(subtotal, invoice, format)}</span>
                    </div>
                )}
                {settings.showTax && (
                    <div className={`${row} px-2.5 py-1`}>
                        <span>
                            {settings.tax} {invoice.taxRate.toLocaleString(format.locale, { style: 'percent' })}
                        </span>
                        <span>{formatMoney(tax, invoice, format)}</span>
                    </div>
                )}
                <div
                    style={{
                        ...typography(settings.totalSize, settings.totalWeight, settings.totalColor),
                        background: colorOf(settings.totalBackground),
                        borderTop: settings.lineColor && `1px solid ${colorOf(settings.lineColor)}`,
                        borderRadius: settings.totalRadius,
                    }}
                    className={`${row} mt-1.5 px-2.5 py-2.5`}
                >
                    <span>{settings.total}</span>
                    <span>{formatMoney(subtotal + tax, invoice, format)}</span>
                </div>
            </div>
        );
    },

    signature(settings, { organization, fill }) {
        const text = fill(settings.caption);
        if (!organization.signature_path && !text) return null;

        const caption = text && <div style={typography(settings.size, settings.weight, settings.color)}>{text}</div>;
        // Without a signature, there's room to sign by hand...
        const signature = (
            <div style={{ justifyContent: justify[settings.align], height: settings.height }} className="flex">
                {organization.signature_path && (
                    <Signature
                        image={`/${organization.signature_path}`}
                        ink={inks[settings.ink]}
                        style={{ transform: turn(settings) }}
                    />
                )}
            </div>
        );

        return (
            <div className={alignment(settings)}>
                {settings.captionAbove ? caption : signature}
                <div className={settings.showLine ? 'my-2 border-b border-current' : 'h-2'} />
                {settings.captionAbove ? signature : caption}
            </div>
        );
    },

    stamp: ({ height }, { organization }) =>
        organization.stamp_path && (
            <img
                src={`/${organization.stamp_path}`}
                alt="Stamp"
                style={{ height }}
                className="block w-auto max-w-none"
            />
        ),

    divider: ({ thickness, line, color }) => (
        <div style={{ borderTop: `${thickness}px ${line} ${colorOf(color) ?? 'currentColor'}` }} />
    ),

    spacer: ({ height }) => <div style={{ height }} />,
};

const inks: Record<string, string> = { blue: penBlue, black: '#1a1a1a', accent: 'var(--accent)' };

/**
 * A signature in the ink of a pen, which soaks into the paper like real ink. The image is only a mask for the ink,
 * and its hidden copy gives the signature its size.
 */
function Signature({ image, ink, style }: { image: string; ink?: string; style: CSSProperties }) {
    if (!ink) {
        return (
            <img data-turns src={image} alt="Signature" style={style} className="h-full max-w-full object-contain" />
        );
    }

    const mask = `url("${image}") center / contain no-repeat`;

    return (
        <div data-turns role="img" aria-label="Signature" style={style} className="relative h-full max-w-full">
            <img src={image} alt="" className="invisible h-full max-w-full object-contain" />
            <div
                style={{ background: ink, mask, WebkitMask: mask, mixBlendMode: 'multiply' }}
                className="absolute inset-0"
            />
        </div>
    );
}

interface Column {
    heading: string;
    align: string;
    value: (item: Invoice['items'][number]) => string;
    hidden?: boolean;
}

function renderBox(block: Block, context: Context) {
    const content = renderBlock(block, context);
    const { boxBackground, boxBorder, padding, radius } = block.settings as BlockSettings<'spacer'>;
    if (!content) return null;

    return (
        <div
            style={{
                background: colorOf(boxBackground),
                border: boxBorder && `1px solid ${colorOf(boxBorder)}`,
                padding,
                borderRadius: radius,
                overflow: radius > 0 ? 'hidden' : undefined,
            }}
        >
            {content}
        </div>
    );
}

function renderBlock<T extends BlockType>({ type, settings }: Block & { type: T }, context: Context) {
    return renderers[type](settings as BlockSettings<T>, context);
}

function typography(fontSize: number, fontWeight: string, color: string): CSSProperties {
    return { fontSize, fontWeight, color: colorOf(color) };
}

function colorOf(color: string) {
    return color === 'accent' ? 'var(--accent)' : color || undefined;
}

function alignment({ align }: { align: string }) {
    return { left: 'text-left', center: 'text-center', right: 'text-right' }[align] ?? '';
}
