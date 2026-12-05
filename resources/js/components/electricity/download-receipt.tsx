import { router } from '@inertiajs/react';
import { Button, Tooltip } from '@xco-agency/corex-ui';
import { useRef, useState } from 'react';
import { createPortal, flushSync } from 'react-dom';

import {
    canDownloadElectricityReceipt,
    ElectricityPrintedReceipt,
    receiptFileName,
    receiptFromStatement,
} from '@/components/electricity/printed-receipt';
import type { ElectricityStatement } from '@/lib/electricity';
import { savePdf } from '@/lib/invoices/pdf';

interface Props {
    statement: ElectricityStatement;
    accountName: string;
}

/** Saves the compact receipt as a PDF, the same way invoices are downloaded. */
export function DownloadElectricityReceipt({ statement, accountName }: Props) {
    const paper = useRef<HTMLDivElement>(null);
    const [shown, setShown] = useState(false);
    const allowed = canDownloadElectricityReceipt(statement);
    const label = allowed ? `Download receipt ${statement.reference}` : 'Confirm the receipt to download it';

    async function download() {
        if (!allowed) return;

        flushSync(() => setShown(true));

        try {
            await savePdf(paper.current!, receiptFileName(statement.reference));
        } catch {
            router.flash('toast', "The PDF couldn't be made");
        } finally {
            setShown(false);
        }
    }

    return (
        <>
            <Tooltip content={label}>
                {/* A wrapper keeps the tooltip when the button is disabled, and stops the row from opening. */}
                <span className="inline-flex" onClick={(event) => event.stopPropagation()}>
                    <Button
                        variant="tertiary"
                        icon="download"
                        accessibilityLabel={label}
                        disabled={!allowed}
                        loading={shown}
                        onClick={download}
                    />
                </span>
            </Tooltip>
            {shown &&
                createPortal(
                    <div inert className="fixed top-0 left-full w-fit">
                        <ElectricityPrintedReceipt ref={paper} {...receiptFromStatement(statement, accountName)} />
                    </div>,
                    document.body,
                )}
        </>
    );
}
