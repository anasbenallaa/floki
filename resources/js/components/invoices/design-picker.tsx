import { router } from '@inertiajs/react';
import { Badge, FlexPopover, Icon } from '@xco-agency/corex-ui';
import { useRef, useState } from 'react';

import { PopoverGroup, PopoverItem, PopoverSearch } from '@/components/invoices/popover-list';
import type { InvoiceDesign, InvoiceOrganization } from '@/lib/invoices/variables';
import { hasWords } from '@/lib/search';

interface Props {
    design: InvoiceDesign;
    organization: InvoiceOrganization;
    organizations: InvoiceOrganization[];
}

/** Shows which design is open, and goes to another. */
export function DesignPicker({ design, organization, organizations }: Props) {
    const button = useRef<HTMLButtonElement>(null);
    const [open, setOpen] = useState(false);

    return (
        <>
            <button
                ref={button}
                type="button"
                aria-haspopup="dialog"
                aria-expanded={open}
                onClick={() => setOpen(!open)}
                className="focus-ring flex h-8 max-w-full min-w-0 items-center gap-2 rounded-lg px-2 hover:bg-neutral-100 aria-expanded:bg-neutral-100"
            >
                <Icon source="receipt" />
                <span className="truncate">
                    {organization.label} invoice <span className="text-neutral-400">/</span> {design.name}
                </span>
                {design.is_default && (
                    <span className="shrink-0 max-md:hidden">
                        <Badge tone="success">Default</Badge>
                    </span>
                )}
                <Icon source="chevron-down" color="subdued" />
            </button>
            {open && (
                <FlexPopover
                    isOpen
                    anchorRef={button}
                    position="bottom-center"
                    width="320px"
                    maxHeight="440px"
                    onClose={() => setOpen(false)}
                >
                    <Designs
                        current={design.id}
                        organizations={organizations}
                        onOpen={(url) => {
                            setOpen(false);
                            if (url !== `/settings/invoices/${design.id}`) router.visit(url);
                        }}
                    />
                </FlexPopover>
            )}
        </>
    );
}

interface DesignsProps {
    current: number;
    organizations: InvoiceOrganization[];
    onOpen: (url: string) => void;
}

function Designs({ current, organizations, onOpen }: DesignsProps) {
    const [search, setSearch] = useState('');

    return (
        <>
            <PopoverSearch label="Search designs" value={search} onChange={setSearch} />
            {organizations.map(({ type, label, designs }) => (
                <PopoverGroup key={type} heading={`${label} invoice`}>
                    {designs
                        .filter(({ name }) => hasWords(search, [label, name]))
                        .map(({ id, name, is_default, updated_at }) => (
                            <PopoverItem
                                key={id}
                                icon={is_default ? 'star' : 'theme-template'}
                                label={name}
                                detail={is_default ? 'Default' : `Edited ${formatDay(updated_at)}`}
                                active={id === current}
                                onClick={() => onOpen(`/settings/invoices/${id}`)}
                            />
                        ))}
                    <PopoverItem
                        icon="plus-circle"
                        label="Create design"
                        accent
                        onClick={() => onOpen(`/settings/invoices/create?organization=${type}`)}
                    />
                </PopoverGroup>
            ))}
        </>
    );
}

function formatDay(value: string) {
    return new Date(value).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
}
