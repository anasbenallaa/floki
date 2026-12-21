/** The pages of WhatsApp, which the sidebar opens in a second panel. */
export const numbersView = { label: 'Numbers', href: '/whatsapp/clients', icon: 'mobile' as const };
export const sendView = { label: 'Send message', href: '/whatsapp/send', icon: 'send' as const };
export const apiKeysView = { label: 'API keys', href: '/whatsapp/api-keys', icon: 'key' as const };

export type NumberStatus = 'pending' | 'pairing' | 'connecting' | 'connected' | 'disconnected' | 'logged_out';

export interface WhatsappNumber {
    id: number;
    client_id: number;
    session_id: string;
    name: string;
    status: NumberStatus;
    phone: string | null;
    display_name: string | null;
    error: string | null;
    last_seen_at: string | null;
    created_at: string;
}

export interface WhatsappClient {
    id: number;
    name: string;
    numbers: WhatsappNumber[];
}

export const statusLabels: Record<NumberStatus, string> = {
    pending: 'Not linked',
    pairing: 'Waiting for scan',
    connecting: 'Connecting',
    connected: 'Connected',
    disconnected: 'Disconnected',
    logged_out: 'Logged out',
};

export const statusTones = {
    pending: undefined,
    pairing: 'warning',
    connecting: 'info',
    connected: 'success',
    disconnected: 'critical',
    logged_out: 'critical',
} as const satisfies Record<NumberStatus, 'success' | 'warning' | 'critical' | 'info' | undefined>;

export function numberLabel(number: Pick<WhatsappNumber, 'name' | 'phone'>) {
    return number.phone ? `${number.name} · +${number.phone}` : number.name;
}

const time = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' });
const day = new Intl.DateTimeFormat(undefined, { day: 'numeric', month: 'short' });

/** When a chat last had a message: the time today, or the day before. */
export function chatTime(at: string | null) {
    if (!at) return '';

    const date = new Date(at);

    return date.toDateString() === new Date().toDateString() ? time.format(date) : day.format(date);
}
