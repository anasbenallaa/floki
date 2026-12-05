import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

import {
    type ElectricityReceiptProps,
    ElectricityPrintedReceipt,
    receiptPageSize,
} from '@/components/electricity/printed-receipt';

interface Props {
    /** What browsers call the file when it's saved as a PDF. */
    title: string;
    receipt: ElectricityReceiptProps;
}

/** The ticket that is printed, laid out off-screen so its height can be measured. */
export function ElectricityReceiptSheet({ title, receipt }: Props) {
    const ticket = useRef<HTMLDivElement>(null);
    const style = useRef<HTMLStyleElement>(null);
    const [body, setBody] = useState<HTMLElement>();

    useEffect(() => setBody(document.body), []);

    useEffect(() => {
        function fit() {
            if (ticket.current && style.current) {
                style.current.textContent = `@page { size: ${receiptPageSize(ticket.current)}; margin: 0 }`;
            }
        }

        fit();

        const observer = ticket.current ? new ResizeObserver(fit) : undefined;
        if (ticket.current) observer?.observe(ticket.current);

        let pageTitle = document.title;

        function start() {
            pageTitle = document.title;
            document.title = title;
            fit();
        }

        function end() {
            document.title = pageTitle;
        }

        window.addEventListener('beforeprint', start);
        window.addEventListener('afterprint', end);

        return () => {
            observer?.disconnect();
            window.removeEventListener('beforeprint', start);
            window.removeEventListener('afterprint', end);
        };
    }, [title, receipt]);

    if (!body) return null;

    return createPortal(
        <div inert className="electricity-receipt-sheet">
            <style ref={style}>{'@page { size: 80mm auto; margin: 0 }'}</style>
            <ElectricityPrintedReceipt ref={ticket} {...receipt} />
        </div>,
        body,
    );
}
