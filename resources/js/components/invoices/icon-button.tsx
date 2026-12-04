import { Clickable, Icon, type IconType, Tooltip } from '@xco-agency/corex-ui';

interface Props {
    label: string;
    icon: IconType;
    active?: boolean;
    disabled?: boolean;
    onClick?: () => void;
}

export function IconButton({ label, icon, active = false, disabled = false, onClick }: Props) {
    return (
        <Tooltip content={label}>
            <Clickable
                accessibilityLabel={label}
                aria-pressed={active || undefined}
                disabled={disabled}
                borderRadius="large-200"
                onClick={onClick}
            >
                <div
                    className={`flex size-8 items-center justify-center rounded-full ${active ? 'bg-neutral-200' : ''} ${disabled ? 'opacity-35' : ''}`}
                >
                    <Icon source={icon} tone={active ? 'info' : undefined} />
                </div>
            </Clickable>
        </Tooltip>
    );
}
