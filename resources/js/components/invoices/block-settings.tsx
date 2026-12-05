import { Button, Icon, Link } from '@xco-agency/corex-ui';
import type { ComponentProps } from 'react';

import { IconButton } from '@/components/invoices/icon-button';
import { SettingGroups } from '@/components/invoices/setting-groups';
import { blocks } from '@/lib/invoices/blocks';
import type { Block } from '@/lib/invoices/layout';

interface Props extends Omit<ComponentProps<typeof SettingGroups>, 'groups' | 'settings'> {
    block: Block;
    onDuplicate: () => void;
    onRemove: () => void;
    onClose: () => void;
}

export function BlockSettings({ block, onDuplicate, onRemove, onClose, ...fields }: Props) {
    const { icon, label, groups } = blocks[block.type];

    return (
        <>
            <div className="flex h-12 shrink-0 items-center gap-2 border-b border-neutral-200 pr-3 pl-5">
                <Icon source={icon} />
                <h2 className="min-w-0 flex-1 truncate text-[14px] font-semibold text-neutral-950">{label}</h2>
                <IconButton label="Duplicate" icon="duplicate" onClick={onDuplicate} />
                <IconButton label="Close" icon="x" onClick={onClose} />
            </div>
            <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
                <SettingGroups {...fields} groups={groups} settings={block.settings} />
                {(['signature', 'stamp'].includes(block.type) || block.settings.image === 'organization') && (
                    <p className="px-5 pb-4">
                        <Link href={fields.settingsURL}>Change the {block.type} in the settings</Link>
                    </p>
                )}
                <div className="flex justify-center border-t border-neutral-200 p-4">
                    <Button variant="tertiary" tone="critical" icon="delete" onClick={onRemove}>
                        Remove block
                    </Button>
                </div>
            </div>
        </>
    );
}
