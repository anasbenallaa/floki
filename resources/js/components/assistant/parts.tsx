import { Icon } from '@xco-agency/corex-ui';
import { type SubmitEvent, type SVGProps, useEffect, useRef } from 'react';

import { PairingCard, pairingOf, UnlockCard } from '@/components/assistant/extras';
import { ProposalCard } from '@/components/assistant/proposal-card';
import { type ChatState } from '@/components/assistant/use-chat';

/** A robot face. The icon set has no bot icon, so this one is drawn here. */
export function BotIcon(props: SVGProps<SVGSVGElement>) {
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

/** The bot in a soft circle, which bobs and blinks while the assistant works. */
export function BotBadge({ busy = false, size = 'large' }: { busy?: boolean; size?: 'small' | 'large' }) {
    return (
        <span
            aria-hidden="true"
            className={`assistant-bot inline-flex shrink-0 items-center justify-center rounded-full bg-neutral-950 text-white ${
                size === 'large' ? 'size-12' : 'size-6'
            } ${busy ? 'assistant-bot-busy' : ''}`}
        >
            <BotIcon className={size === 'large' ? 'size-7' : 'size-4'} />
        </span>
    );
}

const links = /(https?:\/\/[^\s)]+[^\s).,;:!?])/g;

export function Bubble({ mine, text, caret = false }: { mine: boolean; text: string; caret?: boolean }) {
    return (
        <p
            dir="auto"
            className={`assistant-message max-w-[85%] shrink-0 rounded-2xl px-3.5 py-2 break-words whitespace-pre-wrap ${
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
            {caret && <span className="assistant-caret" aria-hidden="true" />}
        </p>
    );
}

/** Three dots while the assistant thinks, or the tool it runs with a shimmer across its words. */
export function Thinking({ state }: { state: ChatState }) {
    const tool = state.activity?.tool;
    const text = tool ? state.activity?.label : 'Thinking…';

    return (
        <div className="assistant-message flex shrink-0 items-center gap-2 self-start px-1 py-1" role="status">
            <BotBadge busy size="small" />
            {tool ? (
                <span className="assistant-shimmer">{text}</span>
            ) : (
                <>
                    <span className="flex items-center gap-1" aria-hidden="true">
                        {[0, 1, 2].map((i) => (
                            <span
                                key={i}
                                className="assistant-dot size-1.5 rounded-full bg-neutral-500"
                                style={{ animationDelay: `${i * 160}ms` }}
                            />
                        ))}
                    </span>
                    <span className="text-neutral-500">{text}</span>
                </>
            )}
        </div>
    );
}

/** The messages of a conversation, what the user just sent, and the cards waiting for a confirmation. */
export function Messages({ state, className = '' }: { state: ChatState; className?: string }) {
    const { chat, sending, streamed, error, update } = state;
    const end = useRef<HTMLDivElement>(null);

    useEffect(() => {
        // Newer browsers return a promise here, which an effect mustn't.
        end.current?.scrollIntoView({ block: 'end' });
    }, [chat, sending, streamed]);

    return (
        <div className={`flex flex-col gap-2.5 ${className}`} role="log">
            {chat?.messages.map((message, index) => (
                <Bubble key={`${chat.conversation_id}-${index}`} mine={message.role === 'user'} text={message.text} />
            ))}
            {sending && (
                <>
                    <Bubble mine text={sending} />
                    {streamed ? <Bubble mine={false} text={streamed} caret /> : <Thinking state={state} />}
                </>
            )}
            {chat?.proposals.map((proposal) => {
                const pairing = pairingOf(proposal);

                return (
                    <div key={proposal.id} className="assistant-message flex shrink-0 flex-col gap-2.5">
                        <ProposalCard proposal={proposal} onChange={update} />
                        {pairing && <PairingCard pairing={pairing} />}
                    </div>
                );
            })}
            {chat?.pairing && !chat.proposals.some((proposal) => pairingOf(proposal)?.id === chat.pairing?.id) && (
                <PairingCard pairing={chat.pairing} />
            )}
            {chat?.unlock && <UnlockCard prompt={chat.unlock} onUnlocked={() => undefined} />}
            {chat?.fallback && (
                <p className="assistant-message shrink-0 self-start px-1 text-xs text-neutral-500">
                    Your own model couldn&apos;t be reached, so DeepSeek answered.
                </p>
            )}
            {error && (
                <p role="alert" className="assistant-message rounded-xl bg-red-50 p-3 text-red-800">
                    {error}
                </p>
            )}
            <div ref={end} />
        </div>
    );
}

export function Unavailable() {
    return (
        <p className="rounded-xl bg-amber-50 p-3 text-amber-900">
            The assistant isn&apos;t configured. Add DEEPSEEK_API_KEY to the server&apos;s environment, then deploy
            again. The rest of Floki works without it.
        </p>
    );
}

interface ComposerProps {
    state: ChatState;
    placeholder?: string;
    autoFocus?: boolean;
}

/** The rounded input card: the message, and under it the bot, a new chat button and send. */
export function Composer({ state, placeholder = 'Work with Floki', autoFocus = false }: ComposerProps) {
    const { chat, draft, setDraft, sending, unavailable, send, startNew } = state;
    const input = useRef<HTMLTextAreaElement>(null);
    const disabled = !chat || unavailable;

    useEffect(() => {
        if (autoFocus && !disabled) input.current?.focus();
    }, [autoFocus, disabled, chat?.conversation_id]);

    function submit(event: SubmitEvent) {
        event.preventDefault();
        void send(draft);
    }

    const canSend = !!draft.trim() && !sending && !disabled;
    const inChat = !!chat && (chat.messages.length > 0 || !!chat.conversation_id);

    return (
        <form
            onSubmit={submit}
            className="assistant-composer rounded-3xl border border-neutral-200 bg-white p-2 shadow-[0_2px_16px_rgb(0_0_0/0.06)] transition-shadow focus-within:border-neutral-300 focus-within:shadow-[0_4px_24px_rgb(0_0_0/0.1)]"
        >
            <textarea
                ref={input}
                value={draft}
                rows={2}
                maxLength={2000}
                disabled={disabled}
                aria-label="Message"
                placeholder={placeholder}
                onChange={(event) => setDraft(event.target.value)}
                onKeyDown={(event) => {
                    if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
                        event.preventDefault();
                        void send(draft);
                    }
                }}
                className="block max-h-40 min-h-12 w-full resize-none bg-transparent px-3 pt-2 text-base text-neutral-900 outline-none placeholder:text-neutral-400 disabled:opacity-60 md:text-sm"
            />
            <div className="flex items-center gap-1 px-1 pb-0.5">
                <span className="flex flex-1 items-center pl-1">
                    <BotBadge busy={!!sending} size="small" />
                </span>
                <button
                    type="button"
                    onClick={startNew}
                    disabled={!inChat || !!sending}
                    aria-label="New chat"
                    title="New chat"
                    className="focus-ring flex size-8 items-center justify-center rounded-full text-neutral-700 transition-colors hover:bg-neutral-100 disabled:opacity-40"
                >
                    <Icon source="plus" />
                </button>
                <button
                    type="submit"
                    disabled={!canSend}
                    aria-label="Send"
                    className={`focus-ring flex size-8 items-center justify-center rounded-full transition-all duration-200 ${
                        canSend ? 'bg-neutral-950 text-white hover:scale-105' : 'bg-neutral-200 text-neutral-400'
                    }`}
                >
                    <Icon source="send" />
                </button>
            </div>
        </form>
    );
}

type RoundIcon =
    | 'maximize'
    | 'minimize'
    | 'x'
    | 'menu'
    | 'layout-sidebar-left'
    | 'arrow-left'
    | 'plus'
    | 'edit'
    | 'delete';

/** A round icon button, like the ones in the header of the side panel. */
export function RoundButton({
    icon,
    label,
    onClick,
    disabled,
}: {
    icon: RoundIcon;
    label: string;
    onClick: () => void;
    disabled?: boolean;
}) {
    return (
        <button
            type="button"
            onClick={onClick}
            disabled={disabled}
            aria-label={label}
            title={label}
            className="focus-ring flex size-8 shrink-0 items-center justify-center rounded-full bg-neutral-100 text-neutral-800 transition-colors hover:bg-neutral-200 disabled:opacity-40"
        >
            <Icon source={icon} />
        </button>
    );
}

export const suggestions = [
    { icon: 'chart-vertical' as const, text: 'Chhal revenu had l3am?' },
    { icon: 'receipt' as const, text: 'Werrini akhir facture' },
    { icon: 'cash-dollar' as const, text: 'Chhal dyal expenses had chher?' },
    { icon: 'plus-circle' as const, text: 'Zid masrouf 20 USD software lyouma' },
];
