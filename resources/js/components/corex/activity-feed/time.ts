const timeZone = 'Africa/Casablanca';

const dayFormat = new Intl.DateTimeFormat('en-CA', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
});

const dateFormat = new Intl.DateTimeFormat('en-US', { timeZone, dateStyle: 'medium' });

const dateTimeFormat = new Intl.DateTimeFormat('en-US', {
    timeZone,
    dateStyle: 'medium',
    timeStyle: 'short',
});

function dayNumber(date: Date) {
    const parts = dayFormat.formatToParts(date);
    const part = (type: string) => Number(parts.find((p) => p.type === type)?.value);

    return Date.UTC(part('year'), part('month') - 1, part('day')) / 86400000;
}

export function formatActivityDate(value: string | null | undefined) {
    if (!value) return '—';
    const date = new Date(value);

    return Number.isNaN(date.getTime()) ? '—' : dateTimeFormat.format(date);
}

export function activityDay(value: string | null, now: Date) {
    if (!value) return 'Unknown date';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return 'Unknown date';

    const difference = dayNumber(now) - dayNumber(date);
    if (difference === 0) return 'Today';
    if (difference === 1) return 'Yesterday';
    if (difference > 1 && difference < 7) return 'Earlier this week';

    return dateFormat.format(date);
}

export function relativeActivityTime(value: string | null, now: Date) {
    if (!value) return '';
    const time = new Date(value).getTime();
    if (Number.isNaN(time)) return '';

    const seconds = Math.max(0, Math.floor((now.getTime() - time) / 1000));
    if (seconds < 60) return 'Just now';

    const units: [string, number][] = [
        ['year', 365 * 86400],
        ['month', 30 * 86400],
        ['day', 86400],
        ['hour', 3600],
        ['minute', 60],
    ];
    const [unit, length] = units.find(([, length]) => seconds >= length) ?? ['minute', 60];
    const count = Math.floor(seconds / length);

    return `${count} ${unit}${count === 1 ? '' : 's'} ago`;
}
