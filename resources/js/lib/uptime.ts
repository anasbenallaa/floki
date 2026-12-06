export type Status = 'up' | 'down' | 'pending' | 'maintenance';

export interface Monitor {
    id: string;
    name: string;
    type: string;
    address: string;
    status: Status;
    responseTime: number | null;
    dayResponseTime: number | null;
    dayUptime: number | null;
    monthUptime: number | null;
    yearUptime: number | null;
    /** The last hour. */
    recent: PartStatus[];
}

/** The monitors come with the ones that need attention first. */
export interface Uptime {
    monitors: Monitor[];
    problem: string;
    checkedAt: string;
}

/** The worst status, partial when it was down for only some of the time, or empty when nothing was recorded. */
export type PartStatus = Status | 'partial' | '';

/** A part of the period that the history of a monitor covers. */
export interface Part {
    startsAt: string;
    status: PartStatus;
    uptime: number | null;
    responseTime: number | null;
}

export interface Change {
    status: Status;
    at: string;
    until: string | null;
}

export interface History {
    /** In seconds. */
    partLength: number;
    parts: Part[];
    changes: Change[];
}

export type Period = 'hour' | 'day' | 'week';

/** Goes to another page without loading the monitors again. */
export const keepMonitors = { only: ['type', 'monitor', 'period', 'history'], preserveState: true };

export const statusLabels: Record<Status, string> = {
    up: 'Up',
    down: 'Down',
    pending: 'Checking',
    maintenance: 'Maintenance',
};

const states: Record<Status, string> = {
    up: 'up',
    down: 'down',
    pending: 'being checked again',
    maintenance: 'in maintenance',
};

/** Tells about the worst status, which is the one of the first monitor. */
export function summarizeUptime(monitors: Monitor[]) {
    const { name, status } = monitors[0];
    const count = monitors.filter((monitor) => monitor.status === status).length;

    if (count === 1) return `${name} is ${states[status]}`;

    return `${count === monitors.length ? 'All' : `${count} of`} ${monitors.length} are ${states[status]}`;
}

/** Rounds down, so only what never was down gets 100%. */
export function formatUptime(ratio: number | null) {
    return ratio === null ? '–' : `${Math.floor(ratio * 10000) / 100}%`;
}

/** Some types of monitors don't measure the time, and have 0. */
export function formatResponseTime(milliseconds: number | null) {
    if (!milliseconds) return '–';

    return `${milliseconds.toLocaleString(undefined, { maximumFractionDigits: milliseconds < 10 ? 1 : 0 })} ms`;
}

/** The types of monitors, grouped and ordered like the form of Uptime Kuma. */
const groups: { heading: string; labels: Record<string, string> }[] = [
    {
        heading: 'General',
        labels: {
            http: 'HTTP(s)',
            keyword: 'HTTP(s) keyword',
            port: 'TCP port',
            ping: 'Ping',
            dns: 'DNS',
            docker: 'Docker container',
            'system-service': 'System service',
            pm2: 'PM2 process',
            'real-browser': 'HTTP(s) browser engine',
            'websocket-upgrade': 'Websocket upgrade',
            sftp: 'SFTP',
        },
    },
    {
        heading: 'Passive',
        labels: {
            push: 'Push',
            manual: 'Manual',
        },
    },
    {
        heading: 'Specific',
        labels: {
            globalping: 'Globalping',
            'grpc-keyword': 'gRPC(s) keyword',
            'json-query': 'HTTP(s) JSON query',
            'kafka-producer': 'Kafka producer',
            mqtt: 'MQTT',
            ntp: 'NTP',
            rabbitmq: 'RabbitMQ',
            'sip-options': 'SIP options ping',
            smtp: 'SMTP',
            snmp: 'SNMP',
            'tailscale-ping': 'Tailscale ping',
        },
    },
    {
        heading: 'Database',
        labels: {
            sqlserver: 'Microsoft SQL Server',
            mongodb: 'MongoDB',
            mysql: 'MySQL/MariaDB',
            oracledb: 'Oracle Database',
            postgres: 'PostgreSQL',
            radius: 'Radius',
            redis: 'Redis',
        },
    },
    {
        heading: 'Game server',
        labels: {
            gamedig: 'GameDig',
            steam: 'Steam game server',
        },
    },
];

const labels = new Map(groups.flatMap((group) => Object.entries(group.labels)));

export function typeLabel(type: string) {
    return labels.get(type) ?? type;
}

/** The groups that have monitors, with the types that are in use. */
export function groupMonitors(monitors: Monitor[]) {
    const used = new Set(monitors.map(({ type }) => type));
    const unknown = [...used].filter((type) => !labels.has(type));

    return [
        ...groups.map(({ heading, labels }) => ({ heading, types: Object.keys(labels) })),
        { heading: 'Other', types: unknown },
    ]
        .map(({ heading, types }) => ({
            heading,
            types: types.filter((type) => used.has(type)),
            monitors: monitors.filter(({ type }) => types.includes(type)),
        }))
        .filter((group) => group.monitors.length > 0);
}
