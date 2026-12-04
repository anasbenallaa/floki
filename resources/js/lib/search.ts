import { useHttp } from '@inertiajs/react';
import { useEffect, useEffectEvent, useState } from 'react';

/** Whether the texts have every word of a search, like the server does it. */
export function hasWords(search: string, texts: (string | null)[]) {
    const all = texts.join('\n').toLowerCase();

    return search
        .toLowerCase()
        .split(/\s+/)
        .every((word) => all.includes(word));
}

/** Something that was found in the user's records. */
export interface Entry {
    label: string;
    detail: string;
    keywords?: string[];
    url: string;
    isFile: boolean;
}

interface Group {
    heading: string;
    entries: Entry[];
}

interface Answer {
    search?: string;
    groups: Group[];
    failed?: boolean;
}

/** Searches the user's records, shortly after the last change of the search. */
export function useEntries(search: string) {
    const [answer, setAnswer] = useState<Answer>({ groups: [] });
    const http = useHttp<Record<string, never>, Group[]>({});

    const find = useEffectEvent(async () => {
        try {
            setAnswer({ search, groups: await http.get(`/search?q=${encodeURIComponent(search)}`) });
        } catch (error) {
            if (!(error instanceof Error && error.name === 'HttpCancelledError')) {
                setAnswer({ search, groups: [], failed: true });
            }
        }
    });

    const cancel = useEffectEvent(() => http.cancel());

    useEffect(() => {
        const timer = setTimeout(() => void find(), search ? 150 : 0);

        return () => {
            clearTimeout(timer);
            cancel();
        };
    }, [search]);

    return { groups: answer.groups, failed: answer.failed, pending: answer.search !== search };
}
