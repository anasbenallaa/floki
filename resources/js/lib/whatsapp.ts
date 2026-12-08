/** The pages of WhatsApp, which the sidebar opens in a second panel. */
export const chatsView = { label: 'Chats', href: '/whatsapp/chats', icon: 'chat' as const };
export const numbersView = { label: 'Numbers', href: '/whatsapp/clients', icon: 'mobile' as const };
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

export interface Chat {
    id: number;
    jid: string;
    name: string | null;
    is_group: boolean;
    last_message_preview: string | null;
    last_message_at: string | null;
    unread_count: number;
}

export type MessageStatus = 'pending' | 'queued' | 'sent' | 'delivered' | 'read' | 'failed' | 'received';

export interface Message {
    id: number;
    message_id: string | null;
    direction: 'in' | 'out';
    sender_name: string | null;
    body: string;
    kind: string;
    sent_at: string;
    status: MessageStatus;
    error: string | null;
    quoted_message_id: string | null;
    quoted_preview: string | null;
    /** What Wasla tells of a photo, video, voice note or document; Floki doesn't have the file. */
    media: { mimetype?: string; size?: number; seconds?: number; file_name?: string } | null;
    /** Emojis on the message, by who reacted. */
    reactions: Record<string, string> | null;
    edited_at: string | null;
    deleted_at: string | null;
}

const mediaLabels: Record<string, string> = {
    image: '📷 Photo',
    video: '🎥 Video',
    audio: '🎤 Audio',
    document: '📄 Document',
    sticker: 'Sticker',
    location: '📍 Location',
    contact: '👤 Contact',
};

/** Describes media that Floki only knows about: its kind, and the file name, length or size when WhatsApp tells. */
export function mediaLabel(message: Pick<Message, 'kind' | 'media'>) {
    const label = mediaLabels[message.kind];
    if (!label) return null;

    const media = message.media;
    const details = [
        media?.file_name,
        media?.seconds ? `${Math.floor(media.seconds / 60)}:${String(media.seconds % 60).padStart(2, '0')}` : null,
        media?.size ? `${Math.max(1, Math.round(media.size / 1024))} KB` : null,
    ].filter(Boolean);

    return details.length ? `${label} · ${details.join(' · ')}` : label;
}

export interface MessagePage {
    data: Message[];
    next_cursor: string | null;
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

/** The phone of a JID, like +212600000000 for 212600000000@s.whatsapp.net. */
export function phoneOf(jid: string) {
    return `+${jid.split(/[@:]/)[0]}`;
}

export function chatName(chat: Pick<Chat, 'name' | 'jid'>) {
    return chat.name || phoneOf(chat.jid);
}

export function numberLabel(number: Pick<WhatsappNumber, 'name' | 'phone'>) {
    return number.phone ? `${number.name} · +${number.phone}` : number.name;
}

const time = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' });
const day = new Intl.DateTimeFormat(undefined, { day: 'numeric', month: 'short' });
const fullDay = new Intl.DateTimeFormat(undefined, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });

export function messageTime(at: string) {
    return time.format(new Date(at));
}

/** When a chat last had a message: the time today, or the day before. */
export function chatTime(at: string | null) {
    if (!at) return '';

    const date = new Date(at);

    return date.toDateString() === new Date().toDateString() ? time.format(date) : day.format(date);
}

export function dayLabel(at: string) {
    const date = new Date(at);
    const today = new Date();
    const yesterday = new Date(today);
    yesterday.setDate(today.getDate() - 1);

    if (date.toDateString() === today.toDateString()) return 'Today';
    if (date.toDateString() === yesterday.toDateString()) return 'Yesterday';

    return fullDay.format(date);
}

/** Merges the latest page of a chat into what it shows, keeping the older messages that it loaded, latest first. */
export function mergeMessages(latest: Message[], shown: Message[]) {
    const byID = new Map(shown.map((message) => [message.id, message]));
    for (const message of latest) byID.set(message.id, message);

    return [...byID.values()].sort((a, b) => b.sent_at.localeCompare(a.sent_at) || b.id - a.id);
}
