import { router, useHttp } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { type Activity, type Chat, type ConversationSummary, type Proposal } from '@/lib/assistant';

type Start = { conversation?: string; fresh?: boolean };

/** The state of a chat with the assistant: loading, sending, and the cards it prepares. */
export function useChat({ conversation, fresh }: Start = {}) {
    const [chat, setChat] = useState<Chat>();
    const [draft, setDraft] = useState('');
    const [sending, setSending] = useState<string>();
    const [activity, setActivity] = useState<Activity>();
    const [streamed, setStreamed] = useState('');
    const [error, setError] = useState<string>();
    const loader = useHttp<Record<string, never>, Chat>({});
    const changer = useHttp<Record<string, never>, { conversations: ConversationSummary[] }>({});
    const watcher = useHttp<Record<string, never>, Activity>({});
    const loaded = useRef(false);
    const unavailable = chat?.configured === false;

    async function load(start: Start = { conversation, fresh }) {
        setError(undefined);
        const query = start.fresh
            ? '?new=1'
            : start.conversation
              ? `?conversation=${encodeURIComponent(start.conversation)}`
              : '';

        try {
            setChat(await loader.get('/assistant' + query));
        } catch {
            setError("The chat couldn't be loaded. Try again.");
        }
    }

    function loadOnce() {
        if (loaded.current) return;
        loaded.current = true;
        void load();
    }

    // While the assistant answers, ask what it's doing, so a running tool can be shown.
    useEffect(() => {
        if (!sending) {
            setActivity(undefined);
            return;
        }
        let stopped = false;
        const ask = async () => {
            try {
                const now = await watcher.get('/assistant/activity');
                if (!stopped) setActivity(now);
            } catch {
                // The indicator just stays on "Thinking…".
            }
        };
        void ask();
        const timer = setInterval(() => void ask(), 600);

        return () => {
            stopped = true;
            clearInterval(timer);
        };
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [sending]);

    async function send(message: string) {
        if (!chat || sending || !message.trim()) return;

        setSending(message.trim());
        setStreamed('');
        setDraft('');
        setError(undefined);

        try {
            const reply = await streamAnswer(message.trim(), chat.conversation_id, (delta) =>
                setStreamed((shown) => shown + delta),
            );

            setChat({ ...reply, configured: true });
        } catch {
            setDraft(message);
            setError("The assistant couldn't answer. Nothing was added to the books. Try again.");
        } finally {
            setSending(undefined);
        }
    }

    function startNew() {
        if (!chat || sending) return;
        setError(undefined);
        setDraft('');
        setChat({ ...chat, conversation_id: '', title: '', messages: [], proposals: [] });
    }

    async function openConversation(id: string) {
        if (sending || id === chat?.conversation_id) return;
        await load({ conversation: id });
    }

    async function rename(id: string, title: string) {
        changer.transform(() => ({ title }));
        const reply = await changer.patch(`/assistant/conversations/${encodeURIComponent(id)}`);
        setChat(
            (shown) =>
                shown && {
                    ...shown,
                    conversations: reply.conversations,
                    title: shown.conversation_id === id ? title : shown.title,
                },
        );
    }

    async function remove(id: string) {
        const reply = await changer.delete(`/assistant/conversations/${encodeURIComponent(id)}`);
        setChat((shown) => {
            if (!shown) return shown;
            if (shown.conversation_id !== id) return { ...shown, conversations: reply.conversations };

            return {
                ...shown,
                conversation_id: '',
                title: '',
                messages: [],
                proposals: [],
                conversations: reply.conversations,
            };
        });
    }

    function update(proposal: Proposal) {
        setChat(
            (shown) =>
                shown && { ...shown, proposals: shown.proposals.map((p) => (p.id === proposal.id ? proposal : p)) },
        );
        // The page under the chat may list what was just added...
        if (proposal.status === 'saved') router.reload();
    }

    return {
        chat,
        draft,
        setDraft,
        sending,
        activity,
        streamed,
        error,
        unavailable,
        load,
        loadOnce,
        send,
        startNew,
        openConversation,
        rename,
        remove,
        update,
    };
}

function xsrfToken() {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

    return match ? decodeURIComponent(match[1]) : '';
}

/**
 * Sends a message and reads the answer as server-sent events, giving each piece of it to onDelta as the model
 * writes it. Falls back to the plain request when the stream can't be read.
 */
async function streamAnswer(message: string, conversation: string, onDelta: (delta: string) => void): Promise<Chat> {
    const response = await fetch('/assistant/messages/stream', {
        method: 'POST',
        credentials: 'same-origin',
        headers: {
            'Content-Type': 'application/json',
            Accept: 'text/event-stream',
            'X-Requested-With': 'XMLHttpRequest',
            'X-XSRF-TOKEN': xsrfToken(),
        },
        body: JSON.stringify({ message, conversation_id: conversation }),
    });
    if (!response.ok || !response.body) throw new Error("The assistant couldn't answer.");

    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    let chat: Chat | undefined;
    let failure: string | undefined;

    const handle = (block: string) => {
        let name = 'update';
        const data: string[] = [];
        for (const line of block.split('\n')) {
            if (line.startsWith('event:')) name = line.slice(6).trim();
            if (line.startsWith('data:')) data.push(line.slice(5).trimStart());
        }
        if (data.length === 0) return;
        const payload = JSON.parse(data.join('\n')) as { delta?: string; chat?: Chat; message?: string };
        if (name === 'delta' && payload.delta) onDelta(payload.delta);
        if (name === 'done' && payload.chat) chat = payload.chat;
        if (name === 'error') failure = payload.message ?? "The assistant couldn't answer.";
    };

    for (;;) {
        const { value, done } = await reader.read();
        buffer += decoder.decode(value, { stream: !done });
        buffer = buffer.replace(/\r\n/g, '\n');
        let end = buffer.indexOf('\n\n');
        while (end >= 0) {
            handle(buffer.slice(0, end));
            buffer = buffer.slice(end + 2);
            end = buffer.indexOf('\n\n');
        }
        if (done) break;
    }
    if (buffer.trim()) handle(buffer);

    if (failure || !chat) throw new Error(failure);

    return chat;
}

export type ChatState = ReturnType<typeof useChat>;
