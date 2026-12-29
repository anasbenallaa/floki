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
    const [error, setError] = useState<string>();
    const loader = useHttp<Record<string, never>, Chat>({});
    const sender = useHttp<Record<string, never>, Chat>({});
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
        setDraft('');
        setError(undefined);
        sender.transform(() => ({ message: message.trim(), conversation_id: chat.conversation_id }));

        try {
            const reply = await sender.post('/assistant/messages');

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

export type ChatState = ReturnType<typeof useChat>;
