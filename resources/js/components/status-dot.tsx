import type { Status } from '@/lib/uptime';

export const statusColors: Record<Status, string> = {
    up: 'bg-emerald-500',
    down: 'bg-red-600',
    pending: 'bg-amber-500',
    maintenance: 'bg-sky-500',
};

/** Gray while the status is unknown. */
export function StatusDot({ status, live = false }: { status?: Status; live?: boolean }) {
    const color = status ? statusColors[status] : 'bg-neutral-500';

    return (
        <span aria-hidden className="relative flex size-full">
            {live && (
                <span
                    className={`absolute size-full animate-ping rounded-full opacity-60 motion-reduce:hidden ${color}`}
                />
            )}
            <span className={`relative size-full rounded-full transition-colors ${color}`} />
        </span>
    );
}
