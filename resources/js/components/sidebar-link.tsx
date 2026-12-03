import { Link } from '@inertiajs/react';
import { Icon, type IconType } from '@xco-agency/corex-ui';

interface Props {
    label: string;
    href: string;
    icon: IconType;
    active: boolean;
}

export function SidebarLink({ label, href, icon, active }: Props) {
    return (
        <Link
            href={href}
            aria-current={active ? 'page' : undefined}
            className={`focus-ring flex h-7.25 ring-inset items-center gap-1.5 rounded-[10px] px-1.5 ${
                active ? 'sidebar-glow bg-[#262626] font-medium text-white' : 'hover:bg-white/8'
            }`}
        >
            <span className={active ? '' : 'opacity-75'}>
                <Icon source={icon} color={active ? 'base' : 'subdued'} />
            </span>
            <span className="sidebar-label">{label}</span>
        </Link>
    );
}
