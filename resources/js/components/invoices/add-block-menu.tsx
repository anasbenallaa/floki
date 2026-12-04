import { FlexPopover } from '@xco-agency/corex-ui';

import { PopoverGroup, PopoverItem } from '@/components/invoices/popover-list';
import type { OrganizationType } from '@/lib/invoices/invoice';
import { type Block, createBlock } from '@/lib/invoices/layout';
import { presetsFor } from '@/lib/invoices/presets';

interface Props {
    organization: OrganizationType;
    anchor: HTMLElement;
    onAdd: (block: Block) => void;
    onClose: () => void;
}

export function AddBlockMenu({ organization, anchor, onAdd, onClose }: Props) {
    return (
        <FlexPopover
            isOpen
            anchorRef={{ current: anchor }}
            position="bottom-start"
            width="260px"
            maxHeight="420px"
            onClose={onClose}
        >
            {presetsFor(organization).map(({ heading, presets }) => (
                <PopoverGroup key={heading} heading={heading}>
                    {presets.map(({ label, icon, type, settings }) => (
                        <PopoverItem
                            key={label}
                            icon={icon}
                            label={label}
                            onClick={() => onAdd(createBlock(type, settings))}
                        />
                    ))}
                </PopoverGroup>
            ))}
        </FlexPopover>
    );
}
