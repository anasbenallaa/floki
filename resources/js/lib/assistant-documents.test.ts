import { describe, expect, it } from 'vitest';

import { documentOf, messageParts } from '@/lib/assistant-documents';

const host = 'floki.anasbenalla.com';

describe('documents in assistant messages', () => {
    it('finds the invoice link of an answer, absolute or relative', () => {
        const text = 'Akher invoice: nmra 2026048. Téléchargiha men: https://floki.anasbenalla.com/invoices/49';
        expect(messageParts(text, host)).toEqual([
            { type: 'text', text: 'Akher invoice: nmra 2026048. Téléchargiha men: ' },
            {
                type: 'document',
                text: 'https://floki.anasbenalla.com/invoices/49',
                document: { kind: 'invoice', id: 49, path: '/invoices/49' },
            },
        ]);
        expect(documentOf('/invoices/7/', host)).toEqual({ kind: 'invoice', id: 7, path: '/invoices/7' });
        expect(messageParts('Here: /invoices/7.', host).at(-1)).toEqual({ type: 'text', text: '.' });
    });

    it('finds Markdown links and hides their syntax', () => {
        expect(messageParts('See [invoice 2026048](https://floki.anasbenalla.com/invoices/49)', host)[1]).toEqual({
            type: 'document',
            text: 'invoice 2026048',
            document: { kind: 'invoice', id: 49, path: '/invoices/49' },
        });
    });

    it('knows receipts, documents and declaration papers', () => {
        expect(documentOf('/electricity/3', host)?.kind).toBe('receipt');
        expect(documentOf('/settings/llc/documents/5', host)).toEqual({
            kind: 'file',
            path: '/settings/llc/documents/5',
            label: 'Download document',
        });
        expect(documentOf('/income/declarations/2026/4/payment-notice', host)).toMatchObject({
            label: 'Download payment notice',
        });
    });

    it('never turns other addresses or pages into downloads', () => {
        expect(documentOf('https://evil.example/invoices/49', host)).toBeNull();
        expect(documentOf('https://floki.anasbenalla.com.evil.example/invoices/49', host)).toBeNull();
        expect(documentOf('//evil.example/invoices/49', host)).toBeNull();
        expect(documentOf('javascript:alert(1)', host)).toBeNull();
        expect(documentOf('/invoices/create', host)).toBeNull();
        expect(documentOf('/invoices/49/details', host)).toBeNull();
        expect(documentOf('/clients/49', host)).toBeNull();
        expect(messageParts('Open https://example.com/invoices/49', host)).toEqual([
            { type: 'text', text: 'Open ' },
            { type: 'link', text: 'https://example.com/invoices/49' },
        ]);
    });

    it('waits for the end of an address that is still being written', () => {
        const text = 'Download: https://floki.anasbenalla.com/invoices/4';
        expect(messageParts(text, host, true).some((part) => part.type === 'document')).toBe(false);
        expect(messageParts(text, host, false).some((part) => part.type === 'document')).toBe(true);
        expect(messageParts(text + ' now', host, true).some((part) => part.type === 'document')).toBe(true);
    });
});
