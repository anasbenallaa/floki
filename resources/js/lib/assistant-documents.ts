/**
 * Documents that Floki AI links to in its answers. The assistant writes the address of an invoice's page, such as
 * https://floki.anasbenalla.com/invoices/49, and the chat shows a download button in its place.
 */

export type FlokiDocument =
    | { kind: 'invoice'; id: number; path: string }
    | { kind: 'receipt'; id: number; path: string }
    | { kind: 'file'; path: string; label: string };

export type MessagePart =
    | { type: 'text'; text: string }
    | { type: 'link'; text: string }
    | { type: 'document'; text: string; document: FlokiDocument };

/** A Markdown link, an absolute address, or a path that starts with a slash. */
const candidates =
    /\[([^\]\n]*)\]\(([^)\s]+)\)|(https?:\/\/[^\s<>()]+[^\s<>().,;:!?'"])|(^|[\s(])(\/(?:invoices|electricity|settings|income)\/[^\s<>()]*[^\s<>().,;:!?'"])/g;

const plainLinks = /(https?:\/\/[^\s)]+[^\s).,;:!?])/g;

/** The document a path of Floki leads to, when it has a download. */
export function documentAt(path: string): FlokiDocument | null {
    const clean = path.split(/[?#]/)[0].replace(/\/+$/, '');
    let match: RegExpMatchArray | null;

    if ((match = clean.match(/^\/invoices\/(\d+)$/))) {
        return { kind: 'invoice', id: Number(match[1]), path: clean };
    }
    if ((match = clean.match(/^\/electricity\/(\d+)$/))) {
        return { kind: 'receipt', id: Number(match[1]), path: clean };
    }
    if (/^\/settings\/(self-employed|llc)\/documents\/\d+$/.test(clean)) {
        return { kind: 'file', path: clean, label: 'Download document' };
    }
    if ((match = clean.match(/^\/income\/declarations\/\d{4}\/[1-4]\/(proof|payment-notice)$/))) {
        return {
            kind: 'file',
            path: clean,
            label: match[1] === 'proof' ? 'Download declaration' : 'Download payment notice',
        };
    }

    return null;
}

/**
 * The document an address leads to. Only Floki's own host counts, so another site's address never becomes a
 * download that the browser makes with the user's session.
 */
export function documentOf(address: string, host: string): FlokiDocument | null {
    if (address.startsWith('/') && !address.startsWith('//')) return documentAt(address);

    let url: URL;
    try {
        url = new URL(address);
    } catch {
        return null;
    }
    if ((url.protocol !== 'https:' && url.protocol !== 'http:') || url.host !== host || url.username || url.password) {
        return null;
    }

    return documentAt(url.pathname);
}

/**
 * Splits a message into text, other links, and Floki documents. While the answer is still being written, a document
 * at the very end stays text, as more of its address may still come.
 */
export function messageParts(text: string, host: string, writing = false): MessagePart[] {
    const parts: MessagePart[] = [];
    let at = 0;

    for (const match of text.matchAll(candidates)) {
        const [whole, markdownLabel, markdownAddress, absolute, before = '', relative] = match;
        const address = markdownAddress ?? absolute ?? relative;
        const start = match.index + (relative !== undefined ? before.length : 0);
        const length = relative !== undefined ? relative.length : whole.length;
        const document = documentOf(address, host);

        if (!document) {
            // A Markdown link to something else stays as it was written.
            if (markdownAddress !== undefined) continue;
            continue;
        }
        if (writing && start + length >= text.length) continue;

        if (start > at) parts.push(...textParts(text.slice(at, start)));
        parts.push({ type: 'document', text: markdownLabel || address, document });
        at = start + length;
    }

    if (at < text.length) parts.push(...textParts(text.slice(at)));

    return parts;
}

/** Text with its other addresses kept as links, as the chat showed them before. */
function textParts(text: string): MessagePart[] {
    return text
        .split(plainLinks)
        .map((part, index): MessagePart => ({ type: index % 2 ? 'link' : 'text', text: part }))
        .filter((part) => part.text !== '');
}

export function hasDocuments(parts: MessagePart[]) {
    return parts.some((part) => part.type === 'document');
}
