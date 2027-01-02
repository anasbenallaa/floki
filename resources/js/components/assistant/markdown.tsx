import { Fragment, type ReactNode } from 'react';

import { DocumentDownload } from '@/components/assistant/document-download';
import { documentOf, messageParts } from '@/lib/assistant-documents';

function plain(text: string, writing: boolean): ReactNode {
    return messageParts(text, window.location.host, writing).map((part, index) =>
        part.type === 'document' ? (
            <DocumentDownload key={index} document={part.document} />
        ) : part.type === 'link' ? (
            <a key={index} href={part.text} className="break-words underline underline-offset-2">
                {part.text}
            </a>
        ) : (
            <Fragment key={index}>{part.text}</Fragment>
        ),
    );
}

const tick = String.fromCharCode(96);

const inlineSyntax = new RegExp(
    [
        String.raw`<TICK>([^<TICK>\n]+)<TICK>`,
        String.raw`\[([^\]\n]*)\]\(([^)\s]+)\)`,
        '(https?://[^\\s<>()]+[^\\s<>().,;:!?"\'*]|https?://[^\\s<>().,;:!?])',
        String.raw`\*\*(.+?)\*\*`,
        String.raw`(?<![\p{L}\p{N}_])__(.+?)__(?![\p{L}\p{N}_])`,
        String.raw`~~(.+?)~~`,
        String.raw`\*([^*\n]+)\*`,
        String.raw`(?<![\p{L}\p{N}_])_([^_\n]+)_(?![\p{L}\p{N}_])`,
    ]
        .join('|')
        .replaceAll('<TICK>', tick),
    'gu',
);

function safeLink(address: string) {
    try {
        const url = new URL(address, window.location.origin);
        if (address.startsWith('/') && !address.startsWith('//') && !address.includes('\\')) return address;
        if (/^https?:\/\//i.test(address) && (url.protocol === 'http:' || url.protocol === 'https:')) return address;
    } catch {
        return null;
    }

    return null;
}

function inline(text: string, writing: boolean, depth = 0): ReactNode[] {
    if (depth > 4) return [<Fragment key="text">{plain(text, writing)}</Fragment>];
    const nodes: ReactNode[] = [];
    let at = 0;

    for (const match of text.matchAll(inlineSyntax)) {
        const start = match.index;
        const [whole, code, label, address, url, bold, underscoreBold, strike, italic, underscoreItalic] = match;
        let node: ReactNode;

        if (code !== undefined) {
            node = <code className="assistant-inline-code">{code}</code>;
        } else if (address !== undefined) {
            const document = documentOf(address, window.location.host);
            const href = safeLink(address);
            if (document && !(writing && start + whole.length >= text.length)) {
                node = <DocumentDownload document={document} />;
            } else if (href) {
                node = (
                    <a href={href} className="break-words underline underline-offset-2">
                        {label || address}
                    </a>
                );
            } else {
                node = whole;
            }
        } else if (url !== undefined) {
            node = plain(url, writing);
        } else if (bold !== undefined || underscoreBold !== undefined) {
            node = <strong>{inline(bold ?? underscoreBold ?? '', writing, depth + 1)}</strong>;
        } else if (strike !== undefined) {
            node = <del>{inline(strike, writing, depth + 1)}</del>;
        } else {
            node = <em>{inline(italic ?? underscoreItalic ?? '', writing, depth + 1)}</em>;
        }

        if (start > at) nodes.push(<Fragment key={'p' + at}>{plain(text.slice(at, start), writing)}</Fragment>);
        nodes.push(<Fragment key={'m' + start}>{node}</Fragment>);
        at = start + whole.length;
    }

    if (at < text.length) nodes.push(<Fragment key={'p' + at}>{plain(text.slice(at), writing)}</Fragment>);

    return nodes;
}

const listItem = /^(\s*)([-*+]|\d+[.)])\s+(.*)$/;
const fencePattern = new RegExp('^\\s*(' + tick + '{3,}|~~~+)(.*)$');
const heading = /^(#{1,6})\s+(.*)$/;
const horizontal = /^\s*([-*_])(?:\s*\1){2,}\s*$/;
const tableDivider = /^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?\s*$/;

function cells(line: string) {
    return line
        .trim()
        .replace(/^\|/, '')
        .replace(/\|$/, '')
        .split(/(?<!\\)\|/)
        .map((cell) => cell.trim().replaceAll('\\|', '|'));
}

function isTable(lines: string[], i: number) {
    return (
        lines[i]?.includes('|') && i + 1 < lines.length && lines[i + 1].includes('-') && tableDivider.test(lines[i + 1])
    );
}

function startsBlock(lines: string[], i: number) {
    const line = lines[i];

    return (
        fencePattern.test(line) ||
        heading.test(line) ||
        horizontal.test(line) ||
        listItem.test(line) ||
        /^\s*>/.test(line) ||
        isTable(lines, i)
    );
}

function linesOf(lines: string[], writing: boolean): ReactNode[] {
    return lines.map((line, i) => (
        <Fragment key={i}>
            {i > 0 && <br />}
            {inline(line, writing)}
        </Fragment>
    ));
}

type ListEntry = { text: string; children: string[] };

function renderList(lines: string[], writing: boolean, key: number): ReactNode {
    const first = lines[0].match(listItem)!;
    const base = first[1].length;
    const ordered = /^\d/.test(first[2]);
    const entries: ListEntry[] = [];

    for (const line of lines) {
        const match = line.match(listItem);
        if (match && match[1].length <= base + 1) {
            entries.push({ text: match[3], children: [] });
        } else if (entries.length > 0) {
            entries[entries.length - 1].children.push(line);
        }
    }

    const items = entries.map((entry, i) => {
        const childIndent = entry.children
            .filter((line) => line.trim())
            .reduce((min, line) => Math.min(min, line.match(/^\s*/)![0].length), 100);
        const children = entry.children.map((line) => line.slice(Math.min(childIndent, line.length)));

        return (
            <li key={i} dir="auto">
                {inline(entry.text, writing)}
                {children.some((line) => line.trim()) && blocks(children, writing)}
            </li>
        );
    });

    return ordered ? (
        <ol key={key} start={parseInt(first[2], 10)}>
            {items}
        </ol>
    ) : (
        <ul key={key}>{items}</ul>
    );
}

function blocks(lines: string[], writing: boolean): ReactNode[] {
    const out: ReactNode[] = [];
    let i = 0;

    while (i < lines.length) {
        const line = lines[i];
        const key = i;
        if (!line.trim()) {
            i++;
            continue;
        }

        const open = line.match(fencePattern);
        if (open) {
            const marker = open[1];
            const code: string[] = [];
            i++;
            while (i < lines.length) {
                const close = lines[i].trim();
                if (close.startsWith(marker) && Array.from(close).every((char) => char === marker[0])) {
                    i++;
                    break;
                }
                code.push(lines[i]);
                i++;
            }
            out.push(
                <pre key={key} dir="ltr">
                    <code>{code.join('\n')}</code>
                </pre>,
            );
            continue;
        }

        const title = line.match(heading);
        if (title) {
            const content = inline(title[2].replace(/\s+#+$/, ''), writing);
            out.push(
                title[1].length <= 2 ? (
                    <h2 key={key} dir="auto">
                        {content}
                    </h2>
                ) : (
                    <h3 key={key} dir="auto">
                        {content}
                    </h3>
                ),
            );
            i++;
            continue;
        }

        if (horizontal.test(line)) {
            out.push(<hr key={key} />);
            i++;
            continue;
        }

        if (isTable(lines, i)) {
            const head = cells(line);
            const rows: string[][] = [];
            i += 2;
            while (i < lines.length && lines[i].trim() && lines[i].includes('|')) {
                rows.push(cells(lines[i]));
                i++;
            }
            out.push(
                <div key={key} className="assistant-table">
                    <table>
                        <thead>
                            <tr>
                                {head.map((cell, index) => (
                                    <th key={index}>{inline(cell, writing)}</th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {rows.map((row, index) => (
                                <tr key={index}>
                                    {head.map((_, column) => (
                                        <td key={column}>{inline(row[column] ?? '', writing)}</td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>,
            );
            continue;
        }

        if (listItem.test(line)) {
            const list: string[] = [];
            const ordered = /^\d/.test(line.match(listItem)![2]);
            const base = line.match(listItem)![1].length;
            while (i < lines.length) {
                const current = lines[i];
                const match = current.match(listItem);
                if (match && !horizontal.test(current)) {
                    if (match[1].length <= base + 1 && /^\d/.test(match[2]) !== ordered) break;
                    list.push(current);
                    i++;
                } else if (
                    !current.trim() &&
                    i + 1 < lines.length &&
                    (listItem.test(lines[i + 1]) || /^\s+\S/.test(lines[i + 1]))
                ) {
                    list.push(current);
                    i++;
                } else if (/^\s+\S/.test(current)) {
                    list.push(current);
                    i++;
                } else {
                    break;
                }
            }
            out.push(renderList(list, writing, key));
            continue;
        }

        if (/^\s*>/.test(line)) {
            const quote: string[] = [];
            while (i < lines.length && /^\s*>/.test(lines[i])) {
                quote.push(lines[i].replace(/^\s*>\s?/, ''));
                i++;
            }
            out.push(<blockquote key={key}>{blocks(quote, writing)}</blockquote>);
            continue;
        }

        const paragraph = [line];
        i++;
        while (i < lines.length && lines[i].trim() && !startsBlock(lines, i)) {
            paragraph.push(lines[i]);
            i++;
        }
        out.push(
            <p key={key} dir="auto">
                {linesOf(paragraph, writing)}
            </p>,
        );
    }

    return out;
}

/** The assistant's answer as Markdown, built as React elements so that no HTML of the answer is ever inserted. */
export function Markdown({ text, writing = false }: { text: string; writing?: boolean }) {
    const content = blocks(text.replaceAll('\r\n', '\n').split('\n'), writing);

    return (
        <>
            {content}
            {writing && <span className="assistant-caret" aria-hidden="true" />}
        </>
    );
}
