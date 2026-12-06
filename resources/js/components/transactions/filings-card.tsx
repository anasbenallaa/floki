import { router, useForm } from '@inertiajs/react';
import { Badge, Button, Card, Link, Modal, Text } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { formatDate, today } from '@/lib/dates';
import { type Filing, filingStatus } from '@/lib/transactions';

interface Props {
    filings: Filing[];
    formedOn: string | null;
}

/** What the company has to file next, which comes back every year once it's filed. */
export function FilingsCard({ filings, formedOn }: Props) {
    const [dialog, setDialog] = useState<{
        filing?: Filing;
        open: boolean;
        key: number;
    }>({ open: false, key: 0 });

    useEffect(() => {
        if (window.location.hash === '#filings') {
            document.getElementById('filings')?.scrollIntoView();
        }
    }, []);

    return (
        <div id="filings">
            <Card heading="Filings">
                {!formedOn && (
                    <p className="text-[13px] leading-5 text-neutral-500">
                        Add the day that the company was formed in <Link href="/settings/llc">LLC settings</Link>, to
                        see when Form 5472 and the Wyoming Annual Report are due.
                    </p>
                )}
                {filings.length > 0 && (
                    <ul className="flex flex-col divide-y divide-neutral-200 text-[13px] leading-5 text-neutral-500">
                        {filings.map((filing) => (
                            <FilingItem
                                key={filing.deadline}
                                filing={filing}
                                onFile={() => setDialog({ filing, open: true, key: dialog.key + 1 })}
                            />
                        ))}
                    </ul>
                )}
                {dialog.filing && (
                    <FilingDialog
                        key={dialog.key}
                        filing={dialog.filing}
                        open={dialog.open}
                        onClose={() => setDialog({ ...dialog, open: false })}
                    />
                )}
            </Card>
        </div>
    );
}

function FilingItem({ filing, onFile }: { filing: Filing; onFile: () => void }) {
    const { label, tone } = filingStatus(filing);
    const { deadline, year, due_on, extended_to, last } = filing;

    return (
        <li className="flex flex-col items-start gap-1 py-3 first:pt-0 last:pb-0">
            <div className="flex w-full items-start justify-between gap-2">
                <span className="font-medium text-neutral-950">{filing.label}</span>
                <Badge tone={tone}>{label}</Badge>
            </div>
            <p>
                {deadline === 'form_5472' ? `For ${year}, due` : 'Due'} {formatDate(due_on)}
                {extended_to && `, or ${formatDate(extended_to)} with Form 7004`}
            </p>
            {deadline !== 'agent_renewal' && (
                <p className="text-neutral-400">Reminded every day from a week before, until it's filed.</p>
            )}
            {last && (
                <p className="flex flex-wrap items-center gap-x-1">
                    {deadline === 'agent_renewal' ? 'Renewed' : `${last.year} filed`} on {formatDate(last.filed_on)}
                    <Button
                        variant="tertiary"
                        tone="critical"
                        size="slim"
                        onClick={() =>
                            router.delete(`/income/llc/filings/${deadline}/${last.year}`, {
                                preserveScroll: true,
                            })
                        }
                    >
                        Undo
                    </Button>
                </p>
            )}
            <div className="pt-1">
                <Button onClick={onFile}>{deadline === 'agent_renewal' ? 'Mark as renewed' : 'Mark as filed'}</Button>
            </div>
        </li>
    );
}

interface DialogProps {
    filing: Filing;
    open: boolean;
    onClose: () => void;
}

function FilingDialog({ filing: { deadline, label, year }, open, onClose }: DialogProps) {
    const form = useForm({ filed_on: today() });
    const isRenewal = deadline === 'agent_renewal';

    function submit() {
        form.put(`/income/llc/filings/${deadline}/${year}`, {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    return (
        <Modal
            heading={deadline === 'form_5472' ? `${label} for ${year}` : `${label} of ${year}`}
            open={open}
            onClose={onClose}
            primaryAction={{
                content: isRenewal ? 'Mark as renewed' : 'Mark as filed',
                loading: form.processing,
                onAction: submit,
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <DateField
                    label={isRenewal ? 'Renewed on' : 'Filed on'}
                    value={form.data.filed_on}
                    onChange={(day) => form.setData('filed_on', day)}
                    error={form.errors.filed_on}
                    required
                />
                {!isRenewal && <Text color="subdued">Keep the filed copy with the documents in LLC settings.</Text>}
            </Form>
        </Modal>
    );
}
