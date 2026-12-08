import { Link, router, useForm, useHttp, usePoll } from '@inertiajs/react';
import { Banner, Button, Card, EmptyState, Modal, SearchField, Select, Spinner, TextField } from '@xco-agency/corex-ui';
import { Fragment, type KeyboardEvent, useEffect, useRef, useState } from 'react';

import { Form } from '@/components/form';
import { Page } from '@/components/page';
import { MessageBubble } from '@/components/whatsapp/message-bubble';
import { NumberStatusBadge } from '@/components/whatsapp/number-status';
import { initials } from '@/lib/initials';
import { hasWords } from '@/lib/search';
import {
    type Chat,
    chatName,
    chatTime,
    dayLabel,
    type Message,
    type MessagePage,
    mergeMessages,
    type NumberStatus,
    phoneOf,
    type WhatsappNumber,
} from '@/lib/whatsapp';

interface ListedNumber {
    id: number;
    name: string;
    phone: string | null;
    display_name: string | null;
    status: NumberStatus;
    unread: number;
}

interface Props {
    numbers: ListedNumber[];
    number: WhatsappNumber | null;
    chats: Chat[];
    chat: Chat | null;
    messages: MessagePage | null;
}

const seconds = 1000;

export default function Chats({ numbers, number, chats, chat, messages }: Props) {
    const [search, setSearch] = useState('');
    const [startingChat, setStartingChat] = useState(false);
    const found = chats.filter((chat) => hasWords(search, [chat.name, chat.jid, chat.last_message_preview]));

    // New messages show up without a reload, in the list and in the open chat...
    usePoll(4 * seconds, { only: ['numbers', 'chats', 'messages'] }, { mode: 'rest', background: 'pause' });

    if (!number) {
        return (
            <Page heading="Chats" backTo={null} inlineSize="small">
                <Card>
                    <EmptyState
                        heading="No WhatsApp numbers yet"
                        action={<Button href="/whatsapp/clients">Add a number</Button>}
                    >
                        Link a number by scanning its QR code, and its chats show up here like in WhatsApp Web.
                    </EmptyState>
                </Card>
            </Page>
        );
    }

    return (
        <Page
            heading="Chats"
            backTo={null}
            inlineSize="large"
            controls={<NumberSwitcher numbers={numbers} current={number} />}
            primaryAction={{ label: 'New chat', phoneIcon: 'chat-new', onClick: () => setStartingChat(true) }}
        >
            <Card padding="none">
                <div className="flex h-[calc(100svh-8.5rem)] min-h-[28rem] overflow-hidden rounded-[inherit]">
                    <aside
                        className={`flex w-full shrink-0 flex-col border-r border-neutral-200 md:w-80 lg:w-96 ${chat ? 'max-md:hidden' : ''}`}
                    >
                        <div className="flex flex-col gap-2 border-b border-neutral-200 p-3">
                            <SearchField
                                label="Search chats"
                                labelAccessibilityVisibility="exclusive"
                                placeholder="Search chats"
                                value={search}
                                onChange={setSearch}
                            />
                            {number.status !== 'connected' && (
                                <Banner tone="warning">
                                    {number.name} isn't linked to WhatsApp right now.{' '}
                                    <Link href={`/whatsapp/numbers/${number.id}`} className="underline">
                                        Link it
                                    </Link>{' '}
                                    to send and get messages.
                                </Banner>
                            )}
                        </div>
                        <ul className="min-h-0 flex-1 overflow-y-auto">
                            {found.length === 0 ? (
                                <li className="p-6 text-center text-[13px] text-neutral-500">
                                    {chats.length === 0
                                        ? 'No chats yet. They arrive when the number is linked, and with every new message.'
                                        : 'No chats found.'}
                                </li>
                            ) : (
                                found.map((listed) => (
                                    <li key={listed.id}>
                                        <ChatRow number={number} chat={listed} active={listed.id === chat?.id} />
                                    </li>
                                ))
                            )}
                        </ul>
                    </aside>
                    <section
                        className={`min-w-0 flex-1 flex-col bg-[#efeae2] ${chat ? 'flex' : 'max-md:hidden md:flex'}`}
                    >
                        {chat && messages ? (
                            <Conversation key={chat.id} number={number} chat={chat} latest={messages} />
                        ) : (
                            <div className="flex flex-1 flex-col items-center justify-center gap-2 p-8 text-center text-[13px] text-neutral-500">
                                <span className="text-[15px] font-medium text-neutral-700">{number.name}</span>
                                Choose a chat to read it and reply.
                            </div>
                        )}
                    </section>
                </div>
            </Card>
            <NewChat open={startingChat} onClose={() => setStartingChat(false)} number={number} />
        </Page>
    );
}

function NumberSwitcher({ numbers, current }: { numbers: ListedNumber[]; current: WhatsappNumber }) {
    const options = numbers.map((number) => ({
        value: String(number.id),
        label: `${number.name}${number.phone ? ` (+${number.phone})` : ''}${number.unread > 0 ? ` · ${number.unread} unread` : ''}`,
    }));

    return (
        <div className="flex items-center gap-2">
            <NumberStatusBadge status={current.status} />
            <div className="w-56 max-sm:w-36">
                <Select
                    label="Number"
                    labelAccessibilityVisibility="exclusive"
                    options={options}
                    value={String(current.id)}
                    onChange={(id: string) => router.visit(`/whatsapp/chats/${id}`)}
                />
            </div>
        </div>
    );
}

function Avatar({ chat }: { chat: Chat }) {
    return (
        <span
            className={`flex size-11 shrink-0 items-center justify-center rounded-full text-[14px] font-medium text-white ${
                chat.is_group ? 'bg-[#00a884]' : 'bg-[#8696a0]'
            }`}
        >
            {chat.name ? initials(chat.name) : '#'}
        </span>
    );
}

function ChatRow({ number, chat, active }: { number: WhatsappNumber; chat: Chat; active: boolean }) {
    return (
        <Link
            href={`/whatsapp/chats/${number.id}/${chat.id}`}
            preserveState
            preserveScroll
            className={`focus-ring flex items-center gap-3 px-3 py-2.5 hover:bg-neutral-50 ${active ? 'bg-neutral-100' : ''}`}
        >
            <Avatar chat={chat} />
            <div className="min-w-0 flex-1 border-b border-neutral-100 pb-2.5">
                <div className="flex items-baseline justify-between gap-2">
                    <span className="truncate text-[15px] text-neutral-950">{chatName(chat)}</span>
                    <span
                        className={`shrink-0 text-[12px] ${chat.unread_count > 0 ? 'font-medium text-[#00a884]' : 'text-neutral-500'}`}
                    >
                        {chatTime(chat.last_message_at)}
                    </span>
                </div>
                <div className="flex items-center justify-between gap-2">
                    <span className="truncate text-[13px] text-neutral-500">{chat.last_message_preview ?? ''}</span>
                    {chat.unread_count > 0 && (
                        <span className="flex h-5 min-w-5 shrink-0 items-center justify-center rounded-full bg-[#25d366] px-1.5 text-[11px] font-semibold text-white">
                            {chat.unread_count}
                        </span>
                    )}
                </div>
            </div>
        </Link>
    );
}

function Conversation({ number, chat, latest }: { number: WhatsappNumber; chat: Chat; latest: MessagePage }) {
    const http = useHttp<Record<string, never>, MessagePage>({});
    const [older, setOlder] = useState<Message[]>([]);
    const [cursor, setCursor] = useState(latest.next_cursor);
    const [replyTo, setReplyTo] = useState<Message>();
    const top = useRef<HTMLDivElement>(null);
    const shown = mergeMessages(latest.data, older);
    const url = `/whatsapp/chats/${number.id}/${chat.id}`;

    async function loadOlder() {
        if (!cursor || http.processing) return;

        try {
            const page = await http.get(`${url}/messages?${new URLSearchParams({ cursor })}`);
            setOlder((loaded) => [...loaded, ...page.data]);
            setCursor(page.next_cursor);
        } catch {
            // Scrolling up again tries again...
        }
    }

    // The top of the chat is the end of the list, which loads the messages before it once it's in sight...
    useEffect(() => {
        const sentinel = top.current;
        if (!sentinel) return;

        const observer = new IntersectionObserver(([entry]) => entry.isIntersecting && void loadOlder(), {
            rootMargin: '200px',
        });
        observer.observe(sentinel);

        return () => observer.disconnect();
    });

    return (
        <>
            <header className="flex h-15 shrink-0 items-center gap-3 border-b border-neutral-200 bg-[#f0f2f5] px-3">
                <Link
                    href={`/whatsapp/chats/${number.id}`}
                    className="focus-ring rounded-full p-1 md:hidden"
                    aria-label="Back to the chats"
                >
                    ‹
                </Link>
                <Avatar chat={chat} />
                <div className="min-w-0 leading-5">
                    <div className="truncate text-[15px] font-medium text-neutral-950">{chatName(chat)}</div>
                    <div className="truncate text-[12.5px] text-neutral-500">
                        {chat.is_group ? 'Group' : phoneOf(chat.jid)}
                    </div>
                </div>
            </header>
            {/* Laid out from the bottom, so that the latest message shows first and older ones load above it... */}
            <div className="flex min-h-0 flex-1 flex-col-reverse gap-1 overflow-y-auto py-3">
                {shown.map((message, index) => {
                    const before = shown[index + 1];
                    const startsDay = !before || dayLabel(before.sent_at) !== dayLabel(message.sent_at);

                    return (
                        <Fragment key={message.id}>
                            <MessageBubble
                                message={message}
                                showSender={chat.is_group && message.direction === 'in'}
                                onReply={() => setReplyTo(message)}
                            />
                            {startsDay && (
                                <div className="my-2 flex justify-center">
                                    <span className="rounded-lg bg-white px-3 py-1 text-[12px] text-neutral-600 shadow-[0_1px_0.5px_#0b141a21]">
                                        {dayLabel(message.sent_at)}
                                    </span>
                                </div>
                            )}
                        </Fragment>
                    );
                })}
                <div ref={top} className="flex min-h-6 justify-center">
                    {http.processing && <Spinner size="base" accessibilityLabel="Loading older messages" />}
                    {!cursor && shown.length > 0 && (
                        <span className="rounded-lg bg-[#fff5c4] px-3 py-1 text-[12px] text-neutral-600">
                            The start of what WhatsApp sent when the number was linked.
                        </span>
                    )}
                </div>
            </div>
            <Composer
                url={url}
                replyTo={replyTo}
                onReplied={() => setReplyTo(undefined)}
                disabled={number.status !== 'connected'}
            />
        </>
    );
}

function Composer({
    url,
    replyTo,
    onReplied,
    disabled,
}: {
    url: string;
    replyTo?: Message;
    onReplied: () => void;
    disabled: boolean;
}) {
    const form = useForm({ text: '', reply_to: '' });
    const input = useRef<HTMLTextAreaElement>(null);

    useEffect(() => {
        form.setData('reply_to', replyTo?.message_id ?? '');
        if (replyTo) input.current?.focus();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [replyTo]);

    function send() {
        if (form.data.text.trim() === '' || form.processing) return;

        form.post(`${url}/messages`, {
            preserveScroll: true,
            preserveState: true,
            only: ['chats', 'messages', 'numbers', 'flash'],
            onSuccess: () => {
                form.reset();
                onReplied();
            },
        });
    }

    function sendOnEnter(event: KeyboardEvent<HTMLTextAreaElement>) {
        if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
            event.preventDefault();
            send();
        }
    }

    return (
        <div className="shrink-0 border-t border-neutral-200 bg-[#f0f2f5] px-3 py-2">
            {replyTo && (
                <div className="mb-2 flex items-start gap-2 rounded-lg border-l-4 border-[#06cf9c] bg-white px-3 py-2 text-[13px]">
                    <div className="min-w-0 flex-1">
                        <div className="font-medium text-[#008069]">
                            {replyTo.direction === 'out' ? 'You' : (replyTo.sender_name ?? 'Them')}
                        </div>
                        <div className="line-clamp-2 text-neutral-600">{replyTo.body}</div>
                    </div>
                    <Button
                        variant="tertiary"
                        icon="x"
                        accessibilityLabel="Don't reply to this message"
                        onClick={onReplied}
                    />
                </div>
            )}
            {(form.errors.text || form.errors.reply_to) && (
                <div className="mb-2 text-[12.5px] text-[#ea0038]">{form.errors.text ?? form.errors.reply_to}</div>
            )}
            <div className="flex items-end gap-2">
                <textarea
                    ref={input}
                    rows={1}
                    value={form.data.text}
                    onChange={(event) => form.setData('text', event.target.value)}
                    onKeyDown={sendOnEnter}
                    disabled={disabled}
                    placeholder={disabled ? 'Link the number to send messages' : 'Type a message'}
                    aria-label="Message"
                    className="max-h-40 min-h-10 flex-1 resize-none rounded-lg border-0 bg-white px-3 py-2.5 text-[14px] leading-5 outline-none [field-sizing:content] placeholder:text-neutral-400 disabled:opacity-60"
                />
                <Button
                    variant="primary"
                    icon="send"
                    accessibilityLabel="Send"
                    loading={form.processing}
                    disabled={disabled || form.data.text.trim() === ''}
                    onClick={send}
                />
            </div>
        </div>
    );
}

function NewChat({ open, onClose, number }: { open: boolean; onClose: () => void; number: WhatsappNumber }) {
    const form = useForm({ to: '', text: '' });
    const complete = form.data.to.trim() !== '' && form.data.text.trim() !== '';

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (complete) form.post(`/whatsapp/chats/${number.id}`, { onSuccess: close });
    }

    return (
        <Modal
            heading={`New chat from ${number.name}`}
            open={open}
            onClose={close}
            primaryAction={{ content: 'Send', disabled: !complete, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <TextField
                    label="Phone number"
                    placeholder="+212 600 000000"
                    value={form.data.to}
                    onChange={(to) => form.setData('to', to)}
                    error={form.errors.to}
                    autoComplete="off"
                    required
                />
                <TextField
                    label="Message"
                    multiline={3}
                    value={form.data.text}
                    onChange={(text) => form.setData('text', text)}
                    error={form.errors.text}
                    required
                />
            </Form>
        </Modal>
    );
}
