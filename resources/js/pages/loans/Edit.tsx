import { useForm } from '@inertiajs/react';
import { Card, FormLayout } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { EditForm } from '@/components/edit-form';
import { AddPayment } from '@/components/loans/add-payment';
import { DeleteLoan } from '@/components/loans/delete-loan';
import { type LoanData, loanData, LoanFields, withCents } from '@/components/loans/loan-fields';
import { LoanSummary } from '@/components/loans/loan-summary';
import { PaymentsCard } from '@/components/loans/payments-card';
import { Page } from '@/components/page';
import { leftOf, type Loan, loanLabels, loansUrl } from '@/lib/loans';

export default function EditLoan({ loan }: { loan: Loan }) {
    const [paying, setPaying] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const form = useForm<LoanData>(loanData(loan.type, loan));

    function save() {
        form.transform(withCents);
        form.patch(`/loans/${loan.id}`, { preserveScroll: true });
    }

    return (
        <Page
            heading={loan.name}
            inlineSize="small"
            backTo={{ label: loanLabels[loan.type].list, href: loansUrl(loan.type) }}
            primaryAction={leftOf(loan) > 0 ? { label: 'Add payment', onClick: () => setPaying(true) } : undefined}
            secondaryActions={[{ label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) }]}
        >
            <div className="flex flex-col gap-4">
                <LoanSummary loans={[loan]} type={loan.type} />
                <PaymentsCard loan={loan} />
                <EditForm form={form} onSave={save}>
                    <Card heading="Details">
                        <FormLayout>
                            <LoanFields form={form} />
                        </FormLayout>
                    </Card>
                </EditForm>
            </div>
            <AddPayment key={loan.payments.length} loan={loan} open={paying} onClose={() => setPaying(false)} />
            <DeleteLoan loan={loan} open={deleting} onClose={() => setDeleting(false)} />
        </Page>
    );
}
