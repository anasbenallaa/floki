import { Icon } from '@xco-agency/corex-ui';
import { Fragment, type SubmitEvent, type SVGProps, useEffect, useRef, useState } from 'react';

import { Markdown } from '@/components/assistant/markdown';
import { PairingCard, pairingOf, UnlockCard } from '@/components/assistant/extras';
import { ProposalCard } from '@/components/assistant/proposal-card';
import { type ChatState } from '@/components/assistant/use-chat';
import { type Proposal } from '@/lib/assistant';
import { clock, LEVELS, useVoice } from '@/components/assistant/voice';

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

export function Bubble({
    mine,
    text,
    caret = false,
    fullPage = false,
}: {
    mine: boolean;
    text: string;
    caret?: boolean;
    fullPage?: boolean;
}) {
    if (!mine) {
        return (
            <div
                dir="auto"
                className={
                    'assistant-message assistant-answer w-full min-w-0 shrink-0 break-words text-neutral-900 ' +
                    (fullPage ? 'text-[15px] leading-7 md:text-base' : 'text-sm leading-6')
                }
            >
                <Markdown text={text} writing={caret} />
            </div>
        );
    }

    return (
        <p
            dir="auto"
            className={
                'assistant-message w-fit max-w-[85%] shrink-0 self-end rounded-3xl bg-neutral-100 px-4 py-2 break-words whitespace-pre-wrap text-neutral-900 ' +
                (fullPage ? 'text-[15px] leading-6' : 'text-sm leading-6')
            }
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
export function Messages({
    state,
    className = '',
    fullPage = false,
}: {
    state: ChatState;
    className?: string;
    fullPage?: boolean;
}) {
    const { chat, sending, streamed, error, update } = state;
    const end = useRef<HTMLDivElement>(null);

    const count = chat?.messages.length ?? 0;

    useEffect(() => {
        // Newer browsers return a promise here, which an effect mustn't.
        end.current?.scrollIntoView({ block: 'end' });
    }, [chat?.conversation_id, count, sending, streamed]);

    function card(proposal: Proposal) {
        const pairing = pairingOf(proposal);

        return (
            <div key={'proposal-' + proposal.id} className="assistant-message flex w-full shrink-0 flex-col gap-2.5">
                <ProposalCard proposal={proposal} onChange={update} />
                {pairing && <PairingCard pairing={pairing} />}
            </div>
        );
    }

    const anchored = new Map<number, Proposal[]>();
    const unanchored: Proposal[] = [];
    for (const proposal of chat?.proposals ?? []) {
        if (proposal.position !== undefined && proposal.position >= 0 && proposal.position <= count) {
            const list = anchored.get(proposal.position) ?? [];
            list.push(proposal);
            anchored.set(proposal.position, list);
        } else {
            unanchored.push(proposal);
        }
    }

    return (
        <div className={'flex flex-col gap-5 ' + className} role="log">
            {chat?.messages.map((message, index) => (
                <Fragment key={chat.conversation_id + '-' + index}>
                    {anchored.get(index)?.map(card)}
                    <Bubble mine={message.role === 'user'} text={message.text} fullPage={fullPage} />
                </Fragment>
            ))}
            {anchored.get(count)?.map(card)}
            {unanchored.map(card)}
            {sending && (
                <>
                    <Bubble mine text={sending} fullPage={fullPage} />
                    {streamed ? (
                        <Bubble mine={false} text={streamed} caret fullPage={fullPage} />
                    ) : (
                        <Thinking state={state} />
                    )}
                </>
            )}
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

/**
 * The live waveform while recording, like Grok: thin rounded gray bars. The newest level enters from the right
 * and the older ones scroll left. How many bars fit depends on the width.
 */
function Waveform({ levels }: { levels: number[] }) {
    const box = useRef<HTMLDivElement>(null);
    const [count, setCount] = useState(40);

    useEffect(() => {
        const element = box.current;
        if (!element) return;
        const measure = () => setCount(Math.max(8, Math.min(LEVELS, Math.floor(element.clientWidth / 5))));
        measure();
        const observer = new ResizeObserver(measure);
        observer.observe(element);

        return () => observer.disconnect();
    }, []);

    const shown = Array.from({ length: count }, (_, index) => levels[levels.length - count + index] ?? 0);

    return (
        <div
            ref={box}
            aria-hidden="true"
            className="flex h-9 min-w-0 flex-1 items-center justify-end gap-[3px] overflow-hidden"
        >
            {shown.map((level, index) => (
                <span
                    key={index}
                    className="assistant-wave-bar w-[2px] shrink-0 rounded-full bg-neutral-400"
                    style={{ height: `${Math.round(3 + level * 25)}px` }}
                />
            ))}
        </div>
    );
}

interface ComposerProps {
    state: ChatState;
    placeholder?: string;
    autoFocus?: boolean;
}

/** Hugeicons SendIcon, from the free @hugeicons/core-free-icons package (v4.5.2).
 *
 * MIT License
 *
 * Copyright (c) 2025 Hugeicons
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */
function SendIcon() {
    return (
        <svg
            viewBox="0 0 24 24"
            width={22}
            height={22}
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-[22px] shrink-0"
            aria-hidden="true"
            focusable="false"
        >
            <path d="M8.87038 6.13264L14.7327 4.19538C18.033 3.10476 19.6831 2.55945 20.5579 3.43426C21.4327 4.30907 20.8874 5.95922 19.7968 9.25953L17.8595 15.1218C16.6236 18.8619 16.0056 20.7319 14.8796 20.9603C14.6411 21.0087 14.3955 21.0129 14.1549 20.9727C13.019 20.7832 12.3132 18.9359 10.9016 15.2413C10.6328 14.5376 10.4983 14.1858 10.2574 13.9127C10.2018 13.8497 10.1424 13.7903 10.0795 13.7348C9.80638 13.4938 9.45455 13.3594 8.75089 13.0906C5.05627 11.679 3.20896 10.9732 3.01945 9.83727C2.97931 9.59669 2.98353 9.35108 3.03189 9.11259C3.26025 7.98657 5.13029 7.36859 8.87038 6.13264Z" />
            <path d="M12.8008 11.1865L15.498 8.48926" />
        </svg>
    );
}

/** Hugeicons PencilEdit02Icon, from the free @hugeicons/core-free-icons package (v4.5.2).
 *
 * MIT License
 *
 * Copyright (c) 2025 Hugeicons
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */
export function NewChatIcon() {
    return (
        <svg
            viewBox="0 0 24 24"
            width={20}
            height={20}
            fill="none"
            stroke="currentColor"
            strokeWidth={1.5}
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-5 shrink-0"
            aria-hidden="true"
            focusable="false"
        >
            <path d="M16.4249 4.60509L17.4149 3.6151C18.2351 2.79497 19.5648 2.79497 20.3849 3.6151C21.205 4.43524 21.205 5.76493 20.3849 6.58507L19.3949 7.57506M16.4249 4.60509L9.76558 11.2644C9.25807 11.772 8.89804 12.4078 8.72397 13.1041L8 16L10.8959 15.276C11.5922 15.102 12.228 14.7419 12.7356 14.2344L19.3949 7.57506M16.4249 4.60509L19.3949 7.57506" />
            <path d="M18.9999 13.5C18.9999 16.7875 18.9999 18.4312 18.092 19.5376C17.9258 19.7401 17.7401 19.9258 17.5375 20.092C16.4312 21 14.7874 21 11.4999 21H11C7.22876 21 5.34316 21 4.17159 19.8284C3.00003 18.6569 3 16.7712 3 13V12.5C3 9.21252 3 7.56879 3.90794 6.46244C4.07417 6.2599 4.2599 6.07417 4.46244 5.90794C5.56879 5 7.21252 5 10.5 5" />
        </svg>
    );
}

/**
 * The composer, like Grok: a rounded capsule with + on the left, the message, and the microphone on the right,
 * then a separate round send button.
 */
export function Composer({ state, placeholder = 'Ask Floki', autoFocus = false }: ComposerProps) {
    const { chat, draft, setDraft, sending, unavailable, send, startNew } = state;
    const input = useRef<HTMLTextAreaElement>(null);
    const disabled = !chat || unavailable;
    const [voiceError, setVoiceError] = useState('');
    const voice = useVoice(
        (text) => {
            setVoiceError('');
            setDraft((current) => (current.trim() ? current.replace(/\s+$/, '') + ' ' + text : text));
            requestAnimationFrame(() => input.current?.focus());
        },
        (message) => setVoiceError(message),
    );

    useEffect(() => {
        if (autoFocus && !disabled) input.current?.focus();
    }, [autoFocus, disabled, chat?.conversation_id]);

    // The message grows with its text, up to a few lines.
    useEffect(() => {
        const element = input.current;
        if (!element) return;
        element.style.height = 'auto';
        element.style.height = Math.min(element.scrollHeight, 160) + 'px';
    }, [draft]);

    function submit(event: SubmitEvent) {
        event.preventDefault();
        void send(draft);
    }

    const canSend = !!draft.trim() && !sending && !disabled && voice.state === 'idle';
    const inChat = !!chat && (chat.messages.length > 0 || !!chat.conversation_id);
    const recording = voice.state === 'recording';

    return (
        <div className="flex flex-col gap-1.5">
            {voiceError && (
                <p role="alert" className="assistant-message rounded-xl bg-red-50 px-3 py-2 text-sm text-red-800">
                    {voiceError}
                </p>
            )}
            <form onSubmit={submit} className="flex items-end gap-2">
                <div
                    className={
                        'assistant-composer flex min-h-12 min-w-0 flex-1 items-end gap-1 rounded-[26px] border bg-white py-1.5 pr-1.5 pl-1.5 shadow-[0_2px_16px_rgb(0_0_0/0.06)] transition-shadow focus-within:shadow-[0_4px_24px_rgb(0_0_0/0.1)] ' +
                        (recording ? 'border-neutral-300' : 'border-neutral-200 focus-within:border-neutral-300')
                    }
                >
                    {recording ? (
                        <button
                            type="button"
                            onClick={voice.cancel}
                            aria-label="Cancel recording"
                            title="Cancel recording"
                            className="focus-ring flex size-9 shrink-0 items-center justify-center rounded-full text-neutral-500 transition-colors hover:bg-neutral-100"
                        >
                            <Icon source="x" />
                        </button>
                    ) : (
                        <button
                            type="button"
                            onClick={startNew}
                            disabled={!inChat || !!sending}
                            aria-label="New chat"
                            title="New chat"
                            className="focus-ring flex size-9 shrink-0 items-center justify-center rounded-full text-neutral-600 transition-colors hover:bg-neutral-100 disabled:opacity-40"
                        >
                            <Icon source="plus" />
                        </button>
                    )}
                    {recording ? (
                        <div className="flex min-h-9 min-w-0 flex-1 items-center gap-3 pr-2 pl-1" role="status">
                            <span className="shrink-0 text-sm text-neutral-500 tabular-nums">
                                <span className="sr-only">Recording </span>
                                {clock(voice.seconds)}
                            </span>
                            <Waveform levels={voice.levels} />
                        </div>
                    ) : voice.state === 'transcribing' ? (
                        <div className="flex min-h-9 min-w-0 flex-1 items-center gap-2 px-2 text-sm" role="status">
                            <span className="flex items-center gap-1" aria-hidden="true">
                                {[0, 1, 2].map((i) => (
                                    <span
                                        key={i}
                                        className="assistant-dot size-1.5 rounded-full bg-neutral-400"
                                        style={{ animationDelay: `${i * 160}ms` }}
                                    />
                                ))}
                            </span>
                            <span className="truncate text-neutral-500">Turning your voice into text…</span>
                        </div>
                    ) : (
                        <textarea
                            ref={input}
                            value={draft}
                            rows={1}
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
                            className="block max-h-40 min-h-9 min-w-0 flex-1 resize-none bg-transparent px-1.5 py-2 text-base leading-5 text-neutral-900 outline-none placeholder:text-neutral-400 disabled:opacity-60 md:text-sm"
                        />
                    )}
                    {voice.supported && !recording && (
                        <button
                            type="button"
                            onClick={() => {
                                setVoiceError('');
                                voice.toggle();
                            }}
                            disabled={disabled || voice.state === 'transcribing'}
                            aria-label="Dictate"
                            title="Dictate"
                            className="focus-ring flex size-9 shrink-0 items-center justify-center rounded-full text-neutral-700 transition-colors hover:bg-neutral-100 disabled:opacity-40"
                        >
                            <Icon source="microphone" />
                        </button>
                    )}
                </div>
                {recording ? (
                    <button
                        type="button"
                        onClick={voice.stop}
                        aria-label="Finish recording"
                        title="Finish recording"
                        className="focus-ring flex size-12 shrink-0 items-center justify-center rounded-full bg-neutral-950 text-white transition-all duration-200 hover:scale-105"
                    >
                        <Icon source="check" />
                    </button>
                ) : (
                    <button
                        type="submit"
                        disabled={!canSend}
                        aria-label="Send"
                        className={
                            'focus-ring flex size-12 shrink-0 items-center justify-center rounded-full bg-neutral-950 text-white transition-all duration-200 ' +
                            (canSend ? 'hover:scale-105' : 'opacity-50 cursor-default')
                        }
                    >
                        <SendIcon />
                    </button>
                )}
            </form>
        </div>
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
