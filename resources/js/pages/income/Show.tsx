import { Card, EmptyState } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { DeleteIncome } from '@/components/income/delete-income';
import { IncomeDialog } from '@/components/income/income-dialog';
import { IncomeStats } from '@/components/income/income-stats';
import { SelfEmployedIncome } from '@/components/income/self-employed-income';
import { Page } from '@/components/page';
import { YearBar } from '@/components/year-bar';
import { today } from '@/lib/dates';
import { type Books, type Income, newDayIn } from '@/lib/income';
import type { OrganizationType } from '@/lib/invoices/invoice';
import { organizationViews } from '@/lib/organizations';

interface Props {
    organization: OrganizationType;
    year: number;
    firstYear: number;
    lastYear: number;
    /** Only self-employed income is kept for now. */
    books?: Books;
}

export default function ShowIncome({ organization, year, firstYear, lastYear, books }: Props) {
    const [dialog, setDialog] = useState<{ of: Income | string; open: boolean; key: number }>({
        of: today(),
        open: false,
        key: 0,
    });
    const [deleting, setDeleting] = useState<Income>();

    const open = (of: Income | string) => setDialog({ of, open: true, key: dialog.key + 1 });
    const close = () => setDialog({ ...dialog, open: false });

    function add({ quarter, quarters }: Books) {
        const { starts_on, ends_on } = quarters[quarter - 1];

        open(newDayIn(starts_on, ends_on));
    }

    return (
        <Page
            heading="Income"
            views={organizationViews('/income', year)}
            inlineSize="large"
            primaryAction={books && { label: 'Add income', phoneIcon: 'plus', onClick: () => add(books) }}
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-4 max-md:pt-2 md:pr-3">
                <YearBar page={`/income/${organization}`} year={year} firstYear={firstYear} lastYear={lastYear}>
                    {books && <IncomeStats books={books} year={year} />}
                </YearBar>
                {books ? (
                    <SelfEmployedIncome books={books} year={year} onAdd={open} onEdit={open} />
                ) : (
                    <Card>
                        <EmptyState heading="No LLC income yet">
                            It will come from the invoices and transactions of your company, once they can be added.
                        </EmptyState>
                    </Card>
                )}
            </div>
            {books && (
                <>
                    <IncomeDialog
                        key={dialog.key}
                        of={dialog.of}
                        clients={books.clients}
                        open={dialog.open}
                        onClose={close}
                        onDelete={(income) => {
                            close();
                            setDeleting(income);
                        }}
                    />
                    <DeleteIncome income={deleting} onClose={() => setDeleting(undefined)} />
                </>
            )}
        </Page>
    );
}
