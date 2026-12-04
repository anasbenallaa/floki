import { Icon, type IconType, SearchField } from '@xco-agency/corex-ui';
import { type ComponentRef, type ReactNode, useEffect, useRef } from 'react';

export function PopoverGroup({ heading, children }: { heading: string; children: ReactNode }) {
    return (
        <section aria-label={heading} className="border-b border-neutral-200 p-1.5 last:border-0">
            <h3 className="px-2 pt-1 pb-1.5 text-[13px] leading-5 font-medium text-neutral-950">{heading}</h3>
            {children}
        </section>
    );
}

interface ItemProps {
    icon?: IconType;
    label: string;
    detail?: string;
    active?: boolean;
    accent?: boolean;
    onClick: () => void;
}

export function PopoverItem({ icon, label, detail, active = false, accent = false, onClick }: ItemProps) {
    return (
        <button
            type="button"
            aria-current={active || undefined}
            onClick={onClick}
            className={`flex w-full items-center gap-2.5 rounded-lg px-2 py-1.5 text-left text-[13px] leading-5 outline-none hover:bg-neutral-100 focus-visible:bg-neutral-100 ${active ? 'bg-neutral-100' : ''} ${accent ? 'text-[#005bd3]' : 'text-neutral-950'}`}
        >
            {icon && <Icon source={icon} tone={accent ? 'info' : undefined} />}
            <span className="min-w-0 flex-1">
                <span className="block truncate">{label}</span>
                {detail !== undefined && <span className="block truncate text-neutral-500">{detail}</span>}
            </span>
        </button>
    );
}

export function PopoverSearch({
    label,
    value,
    onChange,
}: {
    label: string;
    value: string;
    onChange: (value: string) => void;
}) {
    const field = useRef<ComponentRef<typeof SearchField>>(null);

    useEffect(() => field.current?.focus(), []);

    return (
        <div className="sticky top-0 z-10 border-b border-neutral-200 bg-white p-2">
            <SearchField
                ref={field}
                label={label}
                labelAccessibilityVisibility="exclusive"
                placeholder={label}
                autocomplete="off"
                value={value}
                onChange={onChange}
            />
        </div>
    );
}
