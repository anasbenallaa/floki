import { type ReactNode, useState } from 'react';

interface Props {
    label: string;
    keys?: string[];
    disabled?: boolean;
    children: ReactNode;
}

const shown =
    'group-hover/tooltip:visible group-hover/tooltip:translate-x-0 group-hover/tooltip:opacity-100 group-has-focus-visible/tooltip:visible group-has-focus-visible/tooltip:translate-x-0 group-has-focus-visible/tooltip:opacity-100';

export function SidebarTooltip({ label, keys = [], disabled = false, children }: Props) {
    // A click can move the sidebar, and the tooltip shouldn't travel along with it...
    const [pressed, setPressed] = useState(false);

    const visibility = pressed ? 'transition-none' : disabled ? '' : shown;

    return (
        <div
            className="group/tooltip relative"
            onPointerDown={() => setPressed(true)}
            onPointerLeave={() => setPressed(false)}
        >
            {children}
            <div
                aria-hidden
                className={`pointer-events-none invisible absolute top-1/2 left-full z-20 ml-4.5 flex h-7.5 -translate-x-1 -translate-y-1/2 items-center gap-2 rounded-lg bg-neutral-950 px-2 text-[13px] whitespace-nowrap text-white opacity-0 shadow-lg ring-1 ring-white/15 transition-[opacity,translate,visibility] duration-150 ease-out motion-reduce:translate-x-0 ${visibility}`}
            >
                {label}
                {keys.length > 0 && (
                    <span className="-mr-1 flex gap-1">
                        {keys.map((key) => (
                            <kbd
                                key={key}
                                className="flex h-5 min-w-5 items-center justify-center rounded-[5px] bg-[#2f2f2f] px-1 font-sans text-[#a9a9a9]"
                            >
                                {key}
                            </kbd>
                        ))}
                    </span>
                )}
            </div>
        </div>
    );
}
