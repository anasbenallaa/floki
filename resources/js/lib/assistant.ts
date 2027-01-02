export interface Proposal {
    id: number;
    status: 'pending' | 'saving' | 'saved' | 'cancelled' | 'replaced' | 'failed';
    lines: { label: string; value: string }[];
    error: string | null;
    tool?: string;
    result?: unknown;
    /** Number of displayed messages before this card: it stays where it was proposed. */
    position?: number;
    watching?: boolean;
}

export interface ConversationSummary {
    id: string;
    title: string;
    updated_at: string;
}

export interface Chat {
    configured: boolean;
    conversation_id: string;
    title: string;
    messages: { role: 'user' | 'assistant'; text: string }[];
    proposals: Proposal[];
    fallback?: boolean;
    conversations: ConversationSummary[];
    unlock?: UnlockPrompt;
    pairing?: Pairing;
}

export interface Activity {
    tool: string;
    label: string;
}

/** Where the full-page assistant sends the user back to, and whether the side panel was open. */
export const returnKey = 'floki-assistant-return';
export const openKey = 'floki-assistant-open';

export interface UnlockPrompt {
    has_passkey: boolean;
}

export interface Pairing {
    id: number;
    name: string;
    status: string;
    qr_image: string | null;
    pair_code: string | null;
    phone: string | null;
}
