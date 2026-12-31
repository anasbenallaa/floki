import { useState } from 'react';

import { DeleteIncome } from '@/components/income/delete-income';
import { ExportInvoices } from '@/components/income/export-invoices';
import { IncomeDialog } from '@/components/income/income-dialog';
import { IncomeStats } from '@/components/income/income-stats';
import { ReceiptDialog } from '@/components/income/receipt-dialog';
import { SelfEmployedIncome } from '@/components/income/self-employed-income';
import { Page } from '@/components/page';
import { DeleteTransaction } from '@/components/transactions/delete-transaction';
import { LedgerStats } from '@/components/transactions/ledger-stats';
import { LLCIncome } from '@/components/transactions/llc-income';
import { TransactionDialog } from '@/components/transactions/transaction-dialog';
import { YearSwitcher } from '@/components/year-switcher';
import type { Rates } from '@/lib/accounts';
import { today } from '@/lib/dates';
import { type Books, type Income, newDayIn } from '@/lib/income';
import type { OrganizationType } from '@/lib/invoices/invoice';
import { organizationViews } from '@/lib/organizations';
import { firstDayOf, lastDayOf, type Ledger, monthsOfQuarter, type Transaction } from '@/lib/transactions';

interface Props {
    organization: OrganizationType;
    year: number;
    firstYear: number;
    lastYear: number;
    /** The self-employed income. */
    books?: Books;
    /** The transactions of the LLC. */
    ledger?: Ledger;
    rates?: Rates;
}

export default function ShowIncome({ ledger, books, ...props }: Props) {
    return ledger ? <LLCPage ledger={ledger} {...props} /> : <SelfEmployedPage books={books!} {...props} />;
}

/** What's open in a dialog: something to change, or the day of something new. */
function useDialog<Item>() {
    const [dialog, setDialog] = useState<{ of: Item | string; open: boolean; key: number }>({
        of: today(),
        open: false,
        key: 0,
    });

    return {
        ...dialog,
        show: (of: Item | string) => setDialog({ of, open: true, key: dialog.key + 1 }),
        close: () => setDialog({ ...dialog, open: false }),
    };
}

function SelfEmployedPage({ organization, year, firstYear, lastYear, books }: Props & { books: Books }) {
    const dialog = useDialog<Income>();
    const [deleting, setDeleting] = useState<Income>();
    const receipt = useDialog<Income>();
    const [exporting, setExporting] = useState(false);
    const { starts_on, ends_on } = books.quarters[books.quarter - 1];

    return (
        <Page
            heading="Income"
            views={organizationViews('/income', year)}
            inlineSize="large"
            controls={
                <YearSwitcher page={`/income/${organization}`} year={year} firstYear={firstYear} lastYear={lastYear} />
            }
            primaryAction={{
                label: 'Add income',
                phoneIcon: 'plus',
                onClick: () => dialog.show(newDayIn(starts_on, ends_on)),
            }}
            secondaryActions={[{ label: 'Export invoices (PDF)', icon: 'download', onClick: () => setExporting(true) }]}
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-4 max-md:pt-2 md:pr-3">
                <div className="@container relative z-10">
                    <div className="mx-auto w-fit @max-4xl:w-full">
                        <IncomeStats books={books} year={year} />
                    </div>
                </div>
                <SelfEmployedIncome
                    books={books}
                    year={year}
                    onAdd={dialog.show}
                    onEdit={dialog.show}
                    onReceipt={receipt.show}
                />
            </div>
            <IncomeDialog
                key={dialog.key}
                of={dialog.of}
                clients={books.clients}
                open={dialog.open}
                onClose={dialog.close}
                onDelete={(income) => {
                    dialog.close();
                    setDeleting(income);
                }}
            />
            <ReceiptDialog
                key={receipt.key}
                income={typeof receipt.of === 'string' ? undefined : receipt.of}
                open={receipt.open}
                onClose={receipt.close}
            />
            <DeleteIncome income={deleting} onClose={() => setDeleting(undefined)} />
            <ExportInvoices year={year} open={exporting} onClose={() => setExporting(false)} />
        </Page>
    );
}

function LLCPage({ organization, year, firstYear, lastYear, ledger, rates }: Props & { ledger: Ledger }) {
    const dialog = useDialog<Transaction>();
    const [deleting, setDeleting] = useState<Transaction>();
    const months = monthsOfQuarter(ledger.quarter);

    return (
        <Page
            heading="Income"
            views={organizationViews('/income', year)}
            inlineSize="large"
            controls={
                <YearSwitcher page={`/income/${organization}`} year={year} firstYear={firstYear} lastYear={lastYear} />
            }
            primaryAction={{
                label: 'Add transaction',
                phoneIcon: 'plus',
                onClick: () => dialog.show(newDayIn(firstDayOf(year, months[0]), lastDayOf(year, months[2]))),
            }}
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-4 max-md:pt-2 md:pr-3">
                <div className="@container relative z-10">
                    <div className="mx-auto w-fit @max-4xl:w-full">
                        <LedgerStats ledger={ledger} year={year} />
                    </div>
                </div>
                <LLCIncome ledger={ledger} year={year} rates={rates} onAdd={dialog.show} onEdit={dialog.show} />
            </div>
            <TransactionDialog
                key={dialog.key}
                of={dialog.of}
                ledger={ledger}
                rates={rates}
                open={dialog.open}
                onClose={dialog.close}
                onDelete={(transaction) => {
                    dialog.close();
                    setDeleting(transaction);
                }}
            />
            <DeleteTransaction transaction={deleting} onClose={() => setDeleting(undefined)} />
        </Page>
    );
}
