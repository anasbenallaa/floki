import { type ReactNode, useEffect, useState } from 'react';
import { createPortal } from 'react-dom';

interface Props {
    /** What browsers call the file when it's saved as a PDF. */
    title: string;
    /** The size of the paper. */
    size: string;
    children: ReactNode;
}

/** Gets printed instead of the page, however the user starts it. */
export function Printed({ title, size, children }: Props) {
    const [body, setBody] = useState<HTMLElement>();

    useEffect(() => setBody(document.body), []);

    useEffect(() => {
        let pageTitle = document.title;

        function start() {
            pageTitle = document.title;
            document.title = title;
        }

        function end() {
            document.title = pageTitle;
        }

        window.addEventListener('beforeprint', start);
        window.addEventListener('afterprint', end);

        return () => {
            window.removeEventListener('beforeprint', start);
            window.removeEventListener('afterprint', end);
        };
    }, [title]);

    if (!body) return null;

    return createPortal(
        <div className="printed">
            <style>{`@page { size: ${size}; margin: 0 }`}</style>
            {children}
        </div>,
        body,
    );
}
