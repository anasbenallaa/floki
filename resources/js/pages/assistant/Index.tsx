import { Head, router } from '@inertiajs/react';
import { Icon, Spinner } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

import { BotBadge, Composer, Messages, RoundButton, suggestions, Unavailable } from '@/components/assistant/parts';
import { useChat } from '@/components/assistant/use-chat';
import { useConfirm } from '@/components/confirm-dialog';
import { type ConversationSummary, returnKey } from '@/lib/assistant';

interface Props {
    conversation: string;
    fresh: boolean;
}

function read(key: string) {
    try {
        return sessionStorage.getItem(key);
    } catch {
        return null;
    }
}

/** The assistant as a full page: past chats on the left, the conversation in the middle. */
export default function AssistantPage({ conversation, fresh }: Props) {
    const state = useChat({ conversation: conversation || undefined, fresh });
    const { chat, sending, unavailable, loadOnce } = state;
    const confirm = useConfirm();
    const [collapsed, setCollapsed] = useState(false);
    const [drawer, setDrawer] = useState(false);
    const [renaming, setRenaming] = useState<string>();
    const [name, setName] = useState('');

    useEffect(() => {
        loadOnce();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    function back() {
        const to = read(returnKey) || '/dashboard';
        router.visit(to);
    }

    function choose(id: string) {
        setDrawer(false);
        void state.openConversation(id);
        window.history.replaceState(window.history.state, '', `/ai?conversation=${encodeURIComponent(id)}`);
    }

    function startNew() {
        setDrawer(false);
        state.startNew();
        window.history.replaceState(window.history.state, '', '/ai?new=1');
    }

    function remove(item: ConversationSummary) {
        confirm({
            title: `Delete "${item.title}"?`,
            message: 'The chat and its messages are deleted. Transactions you confirmed from it stay in your books.',
            danger: true,
            confirmLabel: 'Delete',
            onConfirm: () => state.remove(item.id),
        });
    }

    async function saveName(id: string) {
        const title = name.trim();
        setRenaming(undefined);
        if (!title) return;
        try {
            await state.rename(id, title);
        } catch {
            // The old name stays.
        }
    }

    const empty = !!chat && !unavailable && chat.messages.length === 0 && !sending;
    const conversations = chat?.conversations ?? [];
    const title = chat?.title || 'New chat';

    const sidebar = (
        <div className="flex h-full flex-col gap-4 p-3">
            <div className="flex items-center justify-between px-1 pt-1">
                <span className="flex items-center gap-2 font-semibold text-black">
                    <BotBadge size="small" />
                    Floki AI
                </span>
                <span className="hidden md:block">
                    <RoundButton
                        icon="layout-sidebar-left"
                        label="Collapse the chats"
                        onClick={() => setCollapsed(true)}
                    />
                </span>
                <span className="md:hidden">
                    <RoundButton icon="x" label="Close the chats" onClick={() => setDrawer(false)} />
                </span>
            </div>

            <button
                type="button"
                onClick={startNew}
                disabled={!chat || !!sending}
                className="focus-ring flex items-center gap-2 rounded-xl px-2 py-2 text-left font-medium text-neutral-900 transition-colors hover:bg-neutral-200/60 disabled:opacity-50"
            >
                <span className="flex size-6 items-center justify-center rounded-full bg-neutral-950 text-white">
                    <Icon source="compose" />
                </span>
                New conversation
            </button>

            <nav aria-label="Conversations" className="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto">
                <p className="px-2 pb-1 text-[11px] font-medium tracking-wider text-neutral-400 uppercase">
                    Conversations
                </p>
                {conversations.length === 0 && <p className="px-2 py-1 text-neutral-400">No conversations yet</p>}
                {conversations.map((item) => {
                    const current = item.id === chat?.conversation_id;
                    if (renaming === item.id) {
                        return (
                            <form
                                key={item.id}
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    void saveName(item.id);
                                }}
                                className="px-1"
                            >
                                <input
                                    autoFocus
                                    value={name}
                                    maxLength={80}
                                    aria-label="Conversation name"
                                    onChange={(event) => setName(event.target.value)}
                                    onBlur={() => void saveName(item.id)}
                                    onKeyDown={(event) => event.key === 'Escape' && setRenaming(undefined)}
                                    className="focus-ring w-full rounded-lg border border-neutral-300 bg-white px-2 py-1.5"
                                />
                            </form>
                        );
                    }

                    return (
                        <div
                            key={item.id}
                            className={`group flex items-center rounded-lg transition-colors ${current ? 'bg-white shadow-sm ring-1 ring-black/5' : 'hover:bg-neutral-200/60'}`}
                        >
                            <button
                                type="button"
                                onClick={() => choose(item.id)}
                                dir="auto"
                                aria-current={current ? 'page' : undefined}
                                className={`focus-ring min-w-0 flex-1 truncate rounded-lg px-2 py-2 text-left ${
                                    current ? 'text-black' : 'text-neutral-600'
                                }`}
                            >
                                {item.title || 'New conversation'}
                            </button>
                            <span className="flex shrink-0 items-center pr-1 opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100 max-md:opacity-100">
                                <button
                                    type="button"
                                    aria-label={`Rename ${item.title}`}
                                    onClick={() => {
                                        setName(item.title);
                                        setRenaming(item.id);
                                    }}
                                    className="focus-ring flex size-7 items-center justify-center rounded-full text-neutral-500 hover:bg-neutral-200 hover:text-black"
                                >
                                    <Icon source="edit" />
                                </button>
                                <button
                                    type="button"
                                    aria-label={`Delete ${item.title}`}
                                    onClick={() => remove(item)}
                                    className="focus-ring flex size-7 items-center justify-center rounded-full text-neutral-500 hover:bg-neutral-200 hover:text-red-700"
                                >
                                    <Icon source="delete" />
                                </button>
                            </span>
                        </div>
                    );
                })}
            </nav>

            <p className="px-2 pb-1 text-[11px] leading-4 text-neutral-400">
                Floki AI only uses the tools of your MCP server. A new transaction is saved only when you confirm it.
            </p>
        </div>
    );

    return (
        <div className="flex h-svh bg-neutral-100 text-[13px] leading-5 text-neutral-700">
            <Head title="Floki AI" />

            <aside
                aria-label="Past chats"
                className={`assistant-sidebar hidden shrink-0 overflow-hidden md:block ${collapsed ? 'w-0' : 'w-72'}`}
            >
                <div className="h-full w-72">{sidebar}</div>
            </aside>

            {drawer && (
                <div className="fixed inset-0 z-500 md:hidden">
                    <button
                        type="button"
                        aria-label="Close the chats"
                        onClick={() => setDrawer(false)}
                        className="assistant-fade absolute inset-0 bg-black/30"
                    />
                    <aside
                        aria-label="Past chats"
                        className="assistant-drawer absolute inset-y-0 left-0 w-72 max-w-[85vw] bg-neutral-100 shadow-xl"
                    >
                        {sidebar}
                    </aside>
                </div>
            )}

            <main className="relative m-0 flex min-w-0 flex-1 flex-col overflow-hidden bg-white md:my-1 md:mr-1 md:rounded-2xl md:ring-1 md:ring-black/5">
                <header className="flex h-14 shrink-0 items-center gap-2 px-3 md:px-4">
                    <span className="md:hidden">
                        <RoundButton icon="menu" label="Show the chats" onClick={() => setDrawer(true)} />
                    </span>
                    {collapsed && (
                        <span className="hidden md:block">
                            <RoundButton
                                icon="layout-sidebar-left"
                                label="Show the chats"
                                onClick={() => setCollapsed(false)}
                            />
                        </span>
                    )}
                    <h1 className="min-w-0 flex-1 truncate text-[15px] font-semibold text-black">{title}</h1>
                    <button
                        type="button"
                        onClick={back}
                        className="focus-ring flex h-8 items-center gap-1.5 rounded-full bg-neutral-100 px-3 font-medium text-neutral-800 transition-colors hover:bg-neutral-200"
                    >
                        <Icon source="arrow-left" />
                        Back
                    </button>
                </header>

                {!chat && !state.error && (
                    <div className="m-auto">
                        <Spinner accessibilityLabel="Loading the chat" />
                    </div>
                )}

                {empty ? (
                    <div className="assistant-message flex min-h-0 flex-1 flex-col items-center justify-center gap-6 overflow-y-auto px-4 pb-16">
                        <div className="flex flex-col items-center gap-3 text-center">
                            <BotBadge />
                            <h2 className="text-3xl font-semibold tracking-tight text-black">How can I help?</h2>
                            <p className="max-w-md text-neutral-500">
                                Ask about your income, expenses, invoices or clients, or tell me what to add.
                            </p>
                        </div>
                        <div className="w-full max-w-2xl">
                            <Composer state={state} placeholder="Write a message…" autoFocus />
                        </div>
                        <div className="flex w-full max-w-2xl flex-col items-center gap-1.5">
                            {suggestions.map((suggestion) => (
                                <button
                                    key={suggestion.text}
                                    type="button"
                                    onClick={() => void state.send(suggestion.text)}
                                    className="focus-ring flex items-center gap-2 rounded-full px-3 py-1.5 text-neutral-600 transition-colors hover:bg-neutral-100 hover:text-black"
                                >
                                    <Icon source={suggestion.icon} />
                                    {suggestion.text}
                                </button>
                            ))}
                        </div>
                    </div>
                ) : (
                    chat && (
                        <>
                            <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 py-4">
                                <div className="mx-auto flex min-h-full w-full max-w-2xl flex-col">
                                    {unavailable && <Unavailable />}
                                    <Messages state={state} className="mt-auto" />
                                </div>
                            </div>
                            <div className="shrink-0 px-4 pt-1 pb-4">
                                <div className="mx-auto w-full max-w-2xl">
                                    <Composer state={state} placeholder="Write a message…" autoFocus />
                                </div>
                            </div>
                        </>
                    )
                )}
                {state.error && !chat && (
                    <p role="alert" className="m-auto rounded-xl bg-red-50 p-3 text-red-800">
                        {state.error}
                    </p>
                )}
            </main>
        </div>
    );
}
