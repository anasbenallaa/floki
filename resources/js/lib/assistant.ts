export interface Proposal {
    id: number;
    status: 'pending' | 'saving' | 'saved' | 'cancelled' | 'replaced' | 'failed';
    lines: { label: string; value: string }[];
    error: string | null;
}

export interface Chat {
    configured: boolean;
    conversation_id: string;
    messages: { role: 'user' | 'assistant'; text: string }[];
    proposals: Proposal[];
}
