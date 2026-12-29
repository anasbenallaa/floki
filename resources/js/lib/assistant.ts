export interface Proposal {
    id: number;
    status: 'pending' | 'saving' | 'saved' | 'cancelled' | 'replaced' | 'failed';
    lines: { label: string; value: string }[];
    error: string | null;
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
    conversations: ConversationSummary[];
}

export interface Activity {
    tool: string;
    label: string;
}

/** Where the full-page assistant sends the user back to, and whether the side panel was open. */
export const returnKey = 'floki-assistant-return';
export const openKey = 'floki-assistant-open';
