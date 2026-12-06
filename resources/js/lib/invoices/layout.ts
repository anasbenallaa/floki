import { type BlockType, blocks, paper, type Settings } from '@/lib/invoices/blocks';

export const parts = ['header', 'body', 'footer'] as const;

export type Part = (typeof parts)[number];

export type Block = {
    id: string;
    type: BlockType;
    hidden: boolean;
    settings: Settings;
};

export type Layout = Record<Part, Block[]> & { settings: Settings };

/** The server saves empty texts as null, and doesn't know the settings that were added later. */
type SavedSettings = Record<string, string | number | boolean | null> | null;
type SavedBlock = Omit<Block, 'settings'> & { settings: SavedSettings };
export type SavedLayout = Record<Part, SavedBlock[] | null> & { settings: SavedSettings };

export function completeLayout(saved: SavedLayout): Layout {
    const complete = (part: Part) =>
        (saved[part] ?? []).map((block) => ({
            ...block,
            settings: completeSettings(blocks[block.type].defaults, upgradeSettings(block)),
        }));

    return {
        settings: completeSettings(paper.defaults, saved.settings),
        header: complete('header'),
        body: complete('body'),
        footer: complete('footer'),
    };
}

/** Designs saved before every column of the items had its own alignment had one for all the numbers. */
function upgradeSettings({ type, settings }: SavedBlock): SavedSettings {
    if (type !== 'items' || !settings || !('numberAlign' in settings)) return settings;

    const { numberAlign, ...rest } = settings;

    return { quantityAlign: numberAlign, priceAlign: numberAlign, amountAlign: numberAlign, ...rest };
}

function completeSettings(defaults: Settings, saved: SavedSettings): Settings {
    const values = Object.entries(saved ?? {}).map(([key, value]) => [key, value ?? '']);

    return { ...defaults, ...Object.fromEntries(values) };
}

export function createBlock(type: BlockType, settings: Settings = {}): Block {
    return { id: createID(), type, hidden: false, settings: { ...blocks[type].defaults, ...settings } };
}

export function copyBlock(block: Block): Block {
    return { ...block, id: createID() };
}

function createID() {
    return Math.random().toString(36).slice(2);
}

export function findBlock(layout: Layout, id: string | undefined) {
    for (const part of parts) {
        const index = layout[part].findIndex((block) => block.id === id);
        if (index >= 0) return { part, index, block: layout[part][index] };
    }
}

export function insertBlock(layout: Layout, part: Part, index: number, block: Block): Layout {
    return { ...layout, [part]: layout[part].toSpliced(index, 0, block) };
}

export function removeBlock(layout: Layout, id: string): Layout {
    return mapParts(layout, (blocks) => blocks.filter((block) => block.id !== id));
}

export function updateBlock(layout: Layout, id: string, changes: Partial<Block>): Layout {
    return mapParts(layout, (blocks) => blocks.map((block) => (block.id === id ? { ...block, ...changes } : block)));
}

/** The index is the one that the block has afterwards. */
export function moveBlock(layout: Layout, id: string, part: Part, index: number): Layout {
    const found = findBlock(layout, id);
    if (!found || (found.part === part && found.index === index)) return layout;

    return insertBlock(removeBlock(layout, id), part, index, found.block);
}

function mapParts(layout: Layout, map: (blocks: Block[]) => Block[]): Layout {
    return { ...layout, header: map(layout.header), body: map(layout.body), footer: map(layout.footer) };
}
