import { router, useHttp } from '@inertiajs/react';
import { Button, Icon, Spinner } from '@xco-agency/corex-ui';
import { type SubmitEvent, type SVGProps, useEffect, useRef, useState } from 'react';

import { ProposalCard } from '@/components/assistant/proposal-card';
import { type Chat, type Proposal } from '@/lib/assistant';

/** A robot face. The icon set has no bot icon, so this one is drawn here. */
function BotIcon(props: SVGProps<SVGSVGElement>) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.8}
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
            {...props}
        >
            <path d="M12 7V4" />
            <circle cx="12" cy="3" r="1" />
            <rect x="4" y="7" width="16" height="12" rx="3" />
            <path d="M2 12v3" />
            <path d="M22 12v3" />
            <circle cx="9" cy="12.5" r="1.2" fill="currentColor" stroke="none" />
            <circle cx="15" cy="12.5" r="1.2" fill="currentColor" stroke="none" />
            <path d="M9.5 16h5" />
        </svg>
    );
}

const examples = ['Chhal revenu had l3am?', 'Werrini akhir facture', 'Zid masrouf 20 USD software lyouma'];

/** The button that opens the chat with the assistant, on every page. */
export function Assistant() {
    const [open, setOpen] = useState(false);
    const [chat, setChat] = useState<Chat>();
    const [draft, setDraft] = useState('');
    const [sending, setSending] = useState<string>();
    const [error, setError] = useState<string>();
    const loader = useHttp<Record<string, never>, Chat>({});
    const sender = useHttp<Record<string, never>, Chat>({});
    const end = useRef<HTMLDivElement>(null);
    const input = useRef<HTMLTextAreaElement>(null);
    const unavailable = chat?.configured === false;

    useEffect(() => {
        // Newer browsers return a promise here, which an effect mustn't.
        end.current?.scrollIntoView({ block: 'end' });
    }, [chat, sending, open]);
    useEffect(() => {
        if (open) input.current?.focus();
    }, [open, chat?.configured]);

    async function load() {
        setError(undefined);

        try {
            setChat(await loader.get('/assistant'));
        } catch {
            setError("The chat couldn't be loaded. Close it and open it again.");
        }
    }

    function show() {
        setOpen(true);
        if (!chat) void load();
    }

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

    function submit(event: SubmitEvent) {
        event.preventDefault();
        void send(draft);
    }

    function update(proposal: Proposal) {
        setChat(
            (shown) =>
                shown && { ...shown, proposals: shown.proposals.map((p) => (p.id === proposal.id ? proposal : p)) },
        );
        // The page under the chat may list what was just added...
        if (proposal.status === 'saved') router.reload();
    }

    if (!open) {
        return (
            <button
                type="button"
                onClick={show}
                aria-label="Open the assistant"
                className="focus-ring p-partial-theme-admin-next-dark fixed right-4 bottom-4 z-400 flex size-12 items-center justify-center rounded-full bg-neutral-950 text-white shadow-xl ring-1 ring-white/10 transition-transform hover:scale-105"
            >
                <Icon source={BotIcon} />
            </button>
        );
    }

    return (
        <section
            aria-label="Assistant"
            onKeyDown={(event) => event.key === 'Escape' && setOpen(false)}
            className="fixed inset-x-2 top-16 bottom-2 z-400 flex flex-col overflow-hidden rounded-2xl bg-white text-[13px] leading-5 text-neutral-700 shadow-2xl ring-1 ring-black/10 md:top-auto md:right-4 md:bottom-4 md:left-auto md:h-[min(40rem,calc(100svh-2rem))] md:w-100"
        >
            <header className="flex h-13 shrink-0 items-center gap-2 border-b border-neutral-200 px-3">
                <h2 className="flex-1 text-base font-medium text-black">Assistant</h2>
                <Button
                    variant="tertiary"
                    disabled={!chat?.messages.length || !!sending}
                    onClick={() => setChat(chat && { ...chat, conversation_id: '', messages: [], proposals: [] })}
                >
                    New chat
                </Button>
                <Button variant="tertiary" icon="x" accessibilityLabel="Close" onClick={() => setOpen(false)} />
            </header>

            <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto overscroll-contain p-3" role="log">
                {!chat && !error && (
                    <div className="m-auto">
                        <Spinner accessibilityLabel="Loading the chat" />
                    </div>
                )}
                {unavailable && (
                    <p className="rounded-xl bg-amber-50 p-3 text-amber-900">
                        The assistant isn&apos;t configured. Add DEEPSEEK_API_KEY to the server&apos;s environment, then
                        deploy again. The rest of Floki works without it.
                    </p>
                )}
                {chat && !unavailable && chat.messages.length === 0 && !sending && (
                    <div className="m-auto flex flex-col items-center gap-2 text-center">
                        <p className="text-neutral-500">Ask about your books, or tell me what to add.</p>
                        {examples.map((example) => (
                            <button
                                key={example}
                                type="button"
                                onClick={() => void send(example)}
                                className="focus-ring rounded-full border border-neutral-200 px-3 py-1 hover:bg-neutral-50"
                            >
                                {example}
                            </button>
                        ))}
                    </div>
                )}

                {chat?.messages.map((message, index) => (
                    <Bubble key={index} mine={message.role === 'user'} text={message.text} />
                ))}
                {sending && (
                    <>
                        <Bubble mine text={sending} />
                        <div className="self-start px-1">
                            <Spinner size="small" accessibilityLabel="The assistant is answering" />
                        </div>
                    </>
                )}
                {chat?.proposals.map((proposal) => (
                    <ProposalCard key={proposal.id} proposal={proposal} onChange={update} />
                ))}
                {error && (
                    <p role="alert" className="rounded-xl bg-red-50 p-3 text-red-800">
                        {error}
                    </p>
                )}
                <div ref={end} />
            </div>

            <form onSubmit={submit} className="flex shrink-0 items-end gap-2 border-t border-neutral-200 p-2">
                <textarea
                    ref={input}
                    value={draft}
                    rows={2}
                    maxLength={2000}
                    disabled={!chat || unavailable}
                    aria-label="Message"
                    placeholder="Write a message…"
                    onChange={(event) => setDraft(event.target.value)}
                    onKeyDown={(event) => {
                        if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
                            event.preventDefault();
                            void send(draft);
                        }
                    }}
                    className="focus-ring min-w-0 flex-1 resize-none rounded-xl border border-neutral-300 px-3 py-2 text-base md:text-[13px]"
                />
                <Button submit variant="primary" disabled={!draft.trim() || !!sending || !chat || unavailable}>
                    Send
                </Button>
            </form>
        </section>
    );
}

const links = /(https?:\/\/[^\s)]+[^\s).,;:!?])/g;

function Bubble({ mine, text }: { mine: boolean; text: string }) {
    return (
        <p
            dir="auto"
            className={`max-w-[85%] shrink-0 rounded-2xl px-3 py-2 break-words whitespace-pre-wrap ${
                mine ? 'self-end bg-neutral-900 text-white' : 'self-start bg-neutral-100 text-neutral-900'
            }`}
        >
            {text.split(links).map((part, index) =>
                index % 2 ? (
                    <a key={index} href={part} className="underline">
                        {part}
                    </a>
                ) : (
                    part
                ),
            )}
        </p>
    );
}
