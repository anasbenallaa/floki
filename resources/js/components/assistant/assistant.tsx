import { router, usePage } from '@inertiajs/react';
import { Icon, Spinner } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

import { BotBadge, BotIcon, Composer, Messages, RoundButton, Unavailable } from '@/components/assistant/parts';
import { useChat } from '@/components/assistant/use-chat';
import { openKey, returnKey } from '@/lib/assistant';

const examples = ['Chhal revenu had l3am?', 'Werrini akhir facture', 'Zid masrouf 20 USD software lyouma'];

function remember(key: string, value?: string) {
    try {
        if (value === undefined) sessionStorage.removeItem(key);
        else sessionStorage.setItem(key, value);
    } catch {
        // Without storage, the panel just starts closed.
    }
}

function remembered(key: string) {
    try {
        return sessionStorage.getItem(key);
    } catch {
        return null;
    }
}

/**
 * The assistant as a side panel docked on the right, like a second card beside the page, which the floating bot
 * button opens. On small screens it covers the page instead.
 */
export function Assistant() {
    const { url } = usePage();
    const [open, setOpen] = useState(false);
    const state = useChat();
    const { chat, sending, unavailable, loadOnce } = state;

    useEffect(() => {
        if (remembered(openKey) === '1') {
            remember(openKey);
            setOpen(true);
            loadOnce();
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    // The full page is the assistant itself, so the panel and its button stay away there.
    if (url.split('?')[0] === '/ai') return null;

    function show() {
        setOpen(true);
        loadOnce();
    }

    function expand() {
        remember(returnKey, url);
        remember(openKey, '1');
        const query =
            !chat || !chat.conversation_id ? '?new=1' : `?conversation=${encodeURIComponent(chat.conversation_id)}`;
        router.visit('/ai' + query);
    }

    const empty = !!chat && !unavailable && chat.messages.length === 0 && !sending;
    const title = chat?.title || 'New chat';

    return (
        <>
            <button
                type="button"
                onClick={show}
                aria-label="Open the assistant"
                aria-expanded={open}
                tabIndex={open ? -1 : 0}
                className={`focus-ring p-partial-theme-admin-next-dark fixed right-4 bottom-4 z-400 flex size-12 items-center justify-center rounded-full bg-neutral-950 text-white shadow-xl ring-1 ring-white/10 transition-all duration-300 hover:scale-105 motion-reduce:transition-none ${
                    open ? 'pointer-events-none scale-75 opacity-0' : 'scale-100 opacity-100'
                }`}
            >
                <Icon source={BotIcon} />
            </button>

            <aside
                aria-label="Assistant"
                aria-hidden={!open}
                inert={!open}
                onKeyDown={(event) => event.key === 'Escape' && setOpen(false)}
                className={`assistant-dock overflow-hidden fixed inset-x-2 top-16 bottom-2 z-400 md:relative md:inset-auto md:z-auto md:h-auto md:shrink-0 ${
                    open ? 'assistant-dock-open' : ''
                }`}
            >
                <div className="assistant-dock-panel flex h-full flex-col overflow-hidden rounded-2xl bg-white text-[13px] leading-5 text-neutral-700 shadow-xl ring-1 ring-black/10 md:my-1 md:mr-1 md:h-[calc(100%-0.5rem)] md:shadow-none">
                    <header className="flex h-14 shrink-0 items-center gap-2 px-4">
                        <h2 className="min-w-0 flex-1 truncate text-[15px] font-semibold text-black">{title}</h2>
                        <RoundButton icon="maximize" label="Open full page" onClick={expand} disabled={!chat} />
                        <RoundButton icon="x" label="Close" onClick={() => setOpen(false)} />
                    </header>

                    <div className="flex min-h-0 flex-1 flex-col overflow-y-auto overscroll-contain px-4 py-3">
                        {!chat && !state.error && (
                            <div className="m-auto">
                                <Spinner accessibilityLabel="Loading the chat" />
                            </div>
                        )}
                        {unavailable && <Unavailable />}
                        {empty && (
                            <div className="assistant-message m-auto flex flex-col items-center gap-4 text-center">
                                <BotBadge />
                                <p className="text-2xl font-semibold tracking-tight text-black">
                                    Where should we begin?
                                </p>
                                <div className="flex flex-col items-center gap-2">
                                    {examples.map((example) => (
                                        <button
                                            key={example}
                                            type="button"
                                            onClick={() => void state.send(example)}
                                            className="focus-ring rounded-full border border-neutral-200 px-3 py-1 text-neutral-600 transition-colors hover:bg-neutral-50 hover:text-black"
                                        >
                                            {example}
                                        </button>
                                    ))}
                                </div>
                            </div>
                        )}
                        {state.error && !chat && (
                            <p role="alert" className="rounded-xl bg-red-50 p-3 text-red-800">
                                {state.error}
                            </p>
                        )}

                        {chat && !empty && <Messages state={state} className="mt-auto" />}
                    </div>

                    <div className="shrink-0 p-3 pt-1">
                        <Composer state={state} autoFocus={open} />
                    </div>
                </div>
            </aside>
        </>
    );
}
