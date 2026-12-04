import { PartTooltip } from '@/components/part-tooltip';
import { statusColors } from '@/components/status-dot';
import { partTime, usePickedPart } from '@/lib/parts';
import { formatUptime, type History, type Part, type Status, statusLabels } from '@/lib/uptime';

const color = (status: Status | '') => (status ? statusColors[status] : 'bg-neutral-200');

/** The latest statuses, as many as there's room for. */
export function RecentStatuses({ statuses }: { statuses: (Status | '')[] }) {
    return (
        <span aria-hidden className="flex h-4.5 justify-end gap-0.5 overflow-hidden">
            {statuses.map((status, index) => (
                <span key={index} className={`w-1 shrink-0 rounded-full ${color(status)}`} />
            ))}
        </span>
    );
}

export function StatusBar({ parts, partLength }: Pick<History, 'parts' | 'partLength'>) {
    const { picked, picking } = usePickedPart(parts);

    return (
        <div {...picking} aria-label="Status over time" className="focus-ring relative flex h-8 touch-pan-y rounded-md">
            {parts.map((part, index) => (
                <span
                    key={part.startsAt}
                    className={`flex flex-1 justify-center px-px transition-opacity sm:px-0.5 ${picked === undefined || picked === index ? '' : 'opacity-50'}`}
                >
                    <span className={`w-full max-w-2.5 rounded-full ${color(part.status)}`} />
                </span>
            ))}
            {picked !== undefined && (
                <PartTooltip
                    position={(picked + 0.5) / parts.length}
                    value={describe(parts[picked])}
                    time={partTime(parts[picked], partLength)}
                    below
                />
            )}
        </div>
    );
}

function describe({ status, uptime }: Part) {
    if (!status) return 'Nothing recorded';
    if (status === 'up' || uptime === 0 || uptime === 1) return statusLabels[status];

    return `${statusLabels[status]}, ${formatUptime(uptime)} up`;
}
