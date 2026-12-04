import { Button, Menu } from '@xco-agency/corex-ui';

import { DesignPicker } from '@/components/invoices/design-picker';
import { IconButton } from '@/components/invoices/icon-button';
import type { InvoiceDesign, InvoiceOrganization } from '@/lib/invoices/variables';
import { commandKey } from '@/lib/shortcuts';

export type Panel = 'blocks' | 'paper';

interface Props {
    design: InvoiceDesign;
    organization: InvoiceOrganization;
    organizations: InvoiceOrganization[];
    panel: Panel;
    changed: boolean;
    saving: boolean;
    onPanel: (panel: Panel) => void;
    onExit: () => void;
    undo?: () => void;
    redo?: () => void;
    onSave: () => void;
    onRename: () => void;
    onDuplicate: () => void;
    onMakeDefault: () => void;
    onDelete: () => void;
}

export function EditorBar({ panel, changed, saving, onPanel, onExit, undo, redo, onSave, ...props }: Props) {
    return (
        <header className="flex h-13 shrink-0 items-center gap-2 border-b border-neutral-200 bg-white px-2 text-neutral-950">
            <div className="flex flex-1 items-center gap-1">
                <IconButton label="Exit" icon="exit" onClick={onExit} />
                <IconButton
                    label="Blocks"
                    icon="layout-section"
                    active={panel === 'blocks'}
                    onClick={() => onPanel('blocks')}
                />
                <IconButton
                    label="Design settings"
                    icon="settings"
                    active={panel === 'paper'}
                    onClick={() => onPanel('paper')}
                />
            </div>
            <DesignPicker design={props.design} organization={props.organization} organizations={props.organizations} />
            <div className="flex flex-1 items-center justify-end gap-1">
                <div className="flex gap-1 max-md:hidden">
                    <IconButton label={`Undo (${commandKey} Z)`} icon="undo" disabled={!undo} onClick={undo} />
                    <IconButton label={`Redo (${commandKey} ⇧ Z)`} icon="redo" disabled={!redo} onClick={redo} />
                </div>
                <Button
                    variant="tertiary"
                    icon="menu-horizontal"
                    accessibilityLabel="More actions"
                    commandFor="design-actions"
                />
                <Menu id="design-actions" accessibilityLabel="More actions">
                    <Button icon="edit" onClick={props.onRename}>
                        Rename
                    </Button>
                    <Button icon="duplicate" onClick={props.onDuplicate}>
                        Duplicate
                    </Button>
                    <Button icon="star" disabled={props.design.is_default} onClick={props.onMakeDefault}>
                        Make default
                    </Button>
                    <Button icon="delete" tone="critical" onClick={props.onDelete}>
                        Delete
                    </Button>
                </Menu>
                <Button variant="primary" disabled={!changed} loading={saving} onClick={onSave}>
                    Save
                </Button>
            </div>
        </header>
    );
}
