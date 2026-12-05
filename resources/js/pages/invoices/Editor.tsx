import { router } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';

import { AddBlockMenu } from '@/components/invoices/add-block-menu';
import { BlockSettings } from '@/components/invoices/block-settings';
import { BlocksPanel } from '@/components/invoices/blocks-panel';
import { Canvas } from '@/components/invoices/canvas';
import { DeleteDesign } from '@/components/invoices/delete-design';
import { EditorBar, type Panel } from '@/components/invoices/editor-bar';
import { RenameDesign } from '@/components/invoices/rename-design';
import { SettingGroups } from '@/components/invoices/setting-groups';
import { UnsavedChanges } from '@/components/unsaved-changes';
import { paper, type PaperSettings } from '@/lib/invoices/blocks';
import { sampleInvoice } from '@/lib/invoices/invoice';
import {
    type Block,
    completeLayout,
    copyBlock,
    findBlock,
    insertBlock,
    type Part,
    removeBlock,
    updateBlock,
} from '@/lib/invoices/layout';
import { frameOf, measureSpot, type Spot } from '@/lib/invoices/placement';
import { fillSample, type InvoiceDesign, type InvoiceOrganization, variablesOf } from '@/lib/invoices/variables';
import { useShortcut } from '@/lib/shortcuts';
import { useHistory } from '@/lib/use-history';

interface Props {
    design: InvoiceDesign;
    organizations: InvoiceOrganization[];
}

/** Every design starts with a history of its own. */
export default function Editor(props: Props) {
    return <DesignEditor key={props.design.id} {...props} />;
}

type Dialog = 'rename' | 'delete';

function DesignEditor({ design, organizations }: Props) {
    const organization = organizations.find(({ designs }) => designs.some(({ id }) => id === design.id))!;
    const url = `/settings/invoices/${design.id}`;
    const settingsURL = `/settings/${organization.type}`;

    const [initial] = useState(() => completeLayout(design.layout));
    const [saved, setSaved] = useState(initial);
    const [saving, setSaving] = useState(false);
    const { present: layout, change, undo, redo } = useHistory(initial);
    const changed = layout !== saved;

    const [panel, setPanel] = useState<Panel>('blocks');
    const [selectedID, setSelectedID] = useState<string>();
    const [adding, setAdding] = useState<{ part: Part; index: number; anchor: HTMLElement }>();
    const [dialog, setDialog] = useState<Dialog>();

    const settings = layout.settings as PaperSettings;
    const invoice = sampleInvoice(organization.type, settings);
    const variables = variablesOf(organization, invoice, layout);
    const selected = findBlock(layout, selectedID);
    const fieldContext = { colors: settings, variables, settingsURL, imagesURL: `${url}/images` };

    function save() {
        if (!changed || saving) return;

        router.patch(
            url,
            { layout },
            {
                preserveScroll: true,
                preserveState: true,
                onStart: () => setSaving(true),
                onFinish: () => setSaving(false),
                onSuccess: () => setSaved(layout),
                onError: () => router.flash('toast', "The design couldn't be saved"),
            },
        );
    }

    useShortcut('s', save);
    useShortcut('z', () => undo?.());
    useShortcut('z', () => redo?.(), { shift: true });

    function addBlock(part: Part, index: number, block: Block) {
        change(insertBlock(layout, part, index, block));
        setAdding(undefined);
        setPanel('blocks');
        setSelectedID(block.id);
    }

    function remove(id: string) {
        change(removeBlock(layout, id));
        if (id === selectedID) setSelectedID(undefined);
    }

    /** Dragging a block, or moving it with the keys, takes it out of the flow of the blocks. */
    function place(id: string, spot: Spot) {
        const found = findBlock(layout, id);
        if (!found) return;

        change(updateBlock(layout, id, { settings: { ...found.block.settings, placed: true, ...spot } }), `${id}place`);
    }

    function changeBlock({ id, settings }: Block, key: string, value: string | number | boolean) {
        // Placing a block from its settings starts where it is, and not in a corner...
        const frame = key === 'placed' && value === true ? frameOf(id) : undefined;
        const spot = frame && measureSpot(frame);

        change(updateBlock(layout, id, { settings: { ...settings, [key]: value, ...spot } }), id + key);
    }

    return (
        <div className="flex h-full flex-col bg-white text-[13px] tracking-[-0.01em] text-neutral-950">
            <EditorBar
                design={design}
                organization={organization}
                organizations={organizations}
                panel={panel}
                changed={changed}
                saving={saving}
                undo={undo}
                redo={redo}
                onPanel={(panel) => {
                    setPanel(panel);
                    setSelectedID(undefined);
                }}
                onExit={() => router.visit('/settings/invoices')}
                onSave={save}
                onRename={() => setDialog('rename')}
                onDuplicate={() =>
                    router.post('/settings/invoices', {
                        organization: organization.type,
                        name: `Copy of ${design.name}`.slice(0, 100),
                        layout,
                    })
                }
                onMakeDefault={() => router.post(`${url}/default`, {}, { preserveState: true, preserveScroll: true })}
                onDelete={() => setDialog('delete')}
            />

            <div className="flex min-h-0 flex-1 max-md:flex-col md:gap-1 md:bg-[#f7f7f7] md:p-1">
                {/* Without room for both, the settings of a block cover the list... */}
                <SidePanel label="Design" open covered={!!selected}>
                    <div className="border-b border-neutral-200 px-5 pt-3.5 pb-3">
                        <h1 className="text-[14px] leading-5 font-semibold">
                            {panel === 'blocks' ? design.name : 'Design settings'}
                        </h1>
                        <p className="leading-5 text-neutral-500">Shown with a sample invoice</p>
                    </div>
                    <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
                        {panel === 'blocks' ? (
                            <BlocksPanel
                                layout={layout}
                                selected={selectedID}
                                fill={(text) => fillSample(text, variables)}
                                onSelect={setSelectedID}
                                onMove={change}
                                onToggle={({ id, hidden }) => change(updateBlock(layout, id, { hidden: !hidden }))}
                                onRemove={remove}
                                onAdd={(part, index, anchor) => setAdding({ part, index, anchor })}
                            />
                        ) : (
                            <SettingGroups
                                {...fieldContext}
                                groups={paper.groups}
                                settings={layout.settings}
                                onChange={(key, value) =>
                                    change({ ...layout, settings: { ...layout.settings, [key]: value } }, key)
                                }
                            />
                        )}
                    </div>
                </SidePanel>

                <Canvas
                    layout={layout}
                    organization={organization}
                    invoice={invoice}
                    variables={variables}
                    selected={selectedID}
                    onSelect={setSelectedID}
                    onAdd={(part, index, anchor) => setAdding({ part, index, anchor })}
                    onPlace={place}
                />

                <SidePanel label="Block settings" open={!!selected}>
                    {selected && (
                        <BlockSettings
                            {...fieldContext}
                            key={selected.block.id}
                            block={selected.block}
                            onChange={(key, value) => changeBlock(selected.block, key, value)}
                            onDuplicate={() => addBlock(selected.part, selected.index + 1, copyBlock(selected.block))}
                            onRemove={() => remove(selected.block.id)}
                            onClose={() => setSelectedID(undefined)}
                        />
                    )}
                </SidePanel>
            </div>

            {adding && (
                <AddBlockMenu
                    organization={organization.type}
                    anchor={adding.anchor}
                    onAdd={(block) => addBlock(adding.part, adding.index, block)}
                    onClose={() => setAdding(undefined)}
                />
            )}
            <RenameDesign design={design} open={dialog === 'rename'} onClose={() => setDialog(undefined)} />
            <DeleteDesign design={design} open={dialog === 'delete'} onClose={() => setDialog(undefined)} />
            <UnsavedChanges
                of="this design"
                changed={changed}
                // A copy of the design has the changes as well...
                keeps={({ data }) => 'layout' in data && data.layout === layout}
            />
        </div>
    );
}

interface SidePanelProps {
    label: string;
    open: boolean;
    covered?: boolean;
    children: ReactNode;
}

function SidePanel({ label, open, covered = false, children }: SidePanelProps) {
    return (
        <aside
            aria-label={label}
            inert={!open}
            className={`sidebar-motion shrink-0 overflow-hidden bg-white transition-[width] max-md:h-[45%] max-md:w-full max-md:border-t max-md:border-neutral-200 md:rounded-xl md:shadow-xs md:ring-1 md:ring-neutral-200 ${open ? 'md:w-75' : 'max-md:hidden md:-ml-1 md:w-0 md:ring-0'} ${covered ? 'max-xl:hidden' : ''}`}
        >
            <div className="flex h-full flex-col md:w-75">{children}</div>
        </aside>
    );
}
