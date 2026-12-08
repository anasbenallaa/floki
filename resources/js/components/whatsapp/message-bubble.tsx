import { Icon, Tooltip } from '@xco-agency/corex-ui';

import { type Message, mediaLabel, messageTime } from '@/lib/whatsapp';

interface Props {
    message: Message;
    /** Shown above the messages of others in a group. */
    showSender: boolean;
    onReply?: () => void;
}

export function MessageBubble({ message, showSender, onReply }: Props) {
    const isOut = message.direction === 'out';
    const media = mediaLabel(message);
    const reactions = Object.values(message.reactions ?? {});

    return (
        <div
            className={`group/message flex px-3 sm:px-[6%] ${isOut ? 'justify-end' : 'justify-start'} ${
                reactions.length > 0 && !message.deleted_at ? 'mb-3' : ''
            }`}
        >
            <div className={`flex max-w-[85%] items-center gap-1 sm:max-w-[65%] ${isOut ? 'flex-row-reverse' : ''}`}>
                <div
                    className={`relative rounded-lg px-2 pt-1.5 pb-1 text-[14px] leading-5 text-neutral-900 shadow-[0_1px_0.5px_#0b141a21] ${
                        isOut ? 'rounded-tr-none bg-[#d9fdd3]' : 'rounded-tl-none bg-white'
                    }`}
                >
                    {showSender && message.sender_name && (
                        <div className="mb-0.5 text-[12.5px] font-medium text-[#1f7aec]">{message.sender_name}</div>
                    )}
                    {message.quoted_preview && (
                        <div
                            className={`mb-1 rounded-md border-l-4 border-[#06cf9c] px-2 py-1 text-[12.5px] text-neutral-600 ${
                                isOut ? 'bg-[#c5ebbf]' : 'bg-neutral-100'
                            }`}
                        >
                            <span className="line-clamp-3 whitespace-pre-wrap">{message.quoted_preview}</span>
                        </div>
                    )}
                    {message.deleted_at ? (
                        <span className="text-neutral-500 italic">This message was deleted</span>
                    ) : (
                        <>
                            {media && (
                                <div
                                    className={`mb-1 rounded-md px-2 py-1.5 text-[13px] text-neutral-600 ${
                                        isOut ? 'bg-[#c5ebbf]' : 'bg-neutral-100'
                                    }`}
                                >
                                    {media}
                                </div>
                            )}
                            <span className="whitespace-pre-wrap break-words">{message.body}</span>
                        </>
                    )}
                    <span className="float-right mt-1.5 ml-3 flex translate-y-0.5 items-center gap-1 text-[11px] leading-none text-neutral-500">
                        {message.edited_at && !message.deleted_at && <span>Edited</span>}
                        {messageTime(message.sent_at)}
                        {isOut && <Ticks message={message} />}
                    </span>
                    {reactions.length > 0 && !message.deleted_at && (
                        <span
                            className={`absolute -bottom-3 flex items-center gap-0.5 rounded-full bg-white px-1.5 py-0.5 text-[12px] leading-none shadow-[0_1px_2px_#0b141a33] ${
                                isOut ? 'right-2' : 'left-2'
                            }`}
                        >
                            {[...new Set(reactions)].join('')}
                            {reactions.length > 1 && (
                                <span className="text-[11px] text-neutral-500">{reactions.length}</span>
                            )}
                        </span>
                    )}
                </div>
                {onReply && message.message_id && !message.deleted_at && (
                    <button
                        type="button"
                        onClick={onReply}
                        aria-label="Reply"
                        className="focus-ring flex size-7 shrink-0 items-center justify-center rounded-full text-neutral-500 opacity-0 transition group-hover/message:opacity-100 hover:bg-white/70 focus-visible:opacity-100"
                    >
                        <Icon source="undo" />
                    </button>
                )}
            </div>
        </div>
    );
}

/** The ticks of WhatsApp: a clock until it's out, one when it's sent, two when it reached the phone, blue once read. */
function Ticks({ message }: { message: Message }) {
    switch (message.status) {
        case 'failed':
            return (
                <Tooltip content={message.error ?? "It couldn't be sent"}>
                    <span className="text-[#ea0038]" aria-label="Not sent">
                        <Icon source="alert-circle" tone="critical" />
                    </span>
                </Tooltip>
            );
        case 'pending':
        case 'queued':
            return <ClockIcon />;
        case 'sent':
            return <TickIcon double={false} read={false} />;
        case 'delivered':
            return <TickIcon double read={false} />;
        case 'read':
            return <TickIcon double read />;
        default:
            return null;
    }
}

function TickIcon({ double, read }: { double: boolean; read: boolean }) {
    const label = read ? 'Read' : double ? 'Delivered' : 'Sent';

    return (
        <svg
            viewBox="0 0 16 11"
            width="16"
            height="11"
            aria-label={label}
            className={read ? 'text-[#53bdeb]' : 'text-neutral-500'}
        >
            <title>{label}</title>
            <path
                fill="currentColor"
                d="M11.07.65 10.4.06a.37.37 0 0 0-.52.06L4.5 7.07 2.12 4.8a.37.37 0 0 0-.52.02l-.6.64a.37.37 0 0 0 .02.52l3.25 3.1a.37.37 0 0 0 .54-.04l6.3-7.87a.37.37 0 0 0-.04-.52Z"
            />
            {double && (
                <path
                    fill="currentColor"
                    d="M15.07.65 14.4.06a.37.37 0 0 0-.52.06L8.5 7.07l-.6-.57-.98 1.22 1.3 1.24a.37.37 0 0 0 .54-.04l6.3-7.87a.37.37 0 0 0-.04-.52Z"
                />
            )}
        </svg>
    );
}

function ClockIcon() {
    return (
        <svg viewBox="0 0 16 16" width="13" height="13" aria-label="Waiting to be sent" className="text-neutral-500">
            <title>Waiting to be sent</title>
            <circle cx="8" cy="8" r="6.5" fill="none" stroke="currentColor" strokeWidth="1.4" />
            <path d="M8 4.5V8l2.5 1.5" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" />
        </svg>
    );
}
