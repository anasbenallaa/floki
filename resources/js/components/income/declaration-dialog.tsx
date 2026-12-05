import { useForm } from '@inertiajs/react';
import { DropZone, FormLayout, Link, Modal, Text } from '@xco-agency/corex-ui';

import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { today } from '@/lib/dates';
import { incomeCurrency, type Paper, papers, paperUrl, type Quarter } from '@/lib/income';
import { formatMoney } from '@/lib/money';

/** In megabytes, as on the server. */
const paperLimit = 10;

interface Props {
    quarter: Quarter;
    year: number;
    open: boolean;
    onClose: () => void;
}

/** Keeps when the user declared a quarter, which they do on the website of the state, with the papers they got there. */
export function DeclarationDialog({ quarter, year, open, onClose }: Props) {
    const { number, revenue, declaration } = quarter;
    const form = useForm<{ declared_on: string; proof: File | null; payment_notice: File | null }>({
        declared_on: declaration?.declared_on ?? today(),
        proof: null,
        payment_notice: null,
    });
    const url = `/income/declarations/${year}/${number}`;
    const options = { preserveScroll: true, onSuccess: onClose };

    function choose(paper: Paper, file: File) {
        if (file.size > paperLimit * 1024 * 1024) {
            form.setError(paper.field, `This file is larger than ${paperLimit} MB.`);
        } else {
            form.clearErrors(paper.field);
            form.setData(paper.field, file);
        }
    }

    function submit() {
        form.put(url, options);
    }

    return (
        <Modal
            heading={`Declaration of Q${number} ${year}`}
            open={open}
            onClose={onClose}
            primaryAction={{ content: 'Save', loading: form.processing, onAction: submit }}
            secondaryActions={[
                { content: 'Cancel', onAction: onClose },
                ...(declaration
                    ? [{ content: 'Not declared', destructive: true, onAction: () => form.delete(url, options) }]
                    : []),
            ]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <DateField
                    label="Declared on"
                    value={form.data.declared_on}
                    onChange={(date) => form.setData('declared_on', date)}
                    error={form.errors.declared_on}
                    details={`With a revenue of ${formatMoney(revenue, incomeCurrency)}.`}
                    required
                />
                <FormLayout.Group>
                    {papers.map((paper) => (
                        <div key={paper.field} className="flex flex-col gap-2">
                            <DropZone
                                label={paper.label}
                                accept=".pdf,.jpg,.jpeg,.png,.webp"
                                onDrop={([file]) => file && choose(paper, file)}
                                onDropRejected={() =>
                                    form.setError(paper.field, 'Choose a PDF, JPG, PNG or WebP file.')
                                }
                                error={form.errors[paper.field]}
                            />
                            <Text color="subdued" aria-live="polite">
                                {form.data[paper.field]?.name ??
                                    (declaration?.[paper.column] ? (
                                        <>
                                            <Link href={paperUrl(year, number, paper)} target="_blank">
                                                Saved
                                            </Link>
                                            . A new file replaces it.
                                        </>
                                    ) : (
                                        `Up to ${paperLimit} MB.`
                                    ))}
                            </Text>
                        </div>
                    ))}
                </FormLayout.Group>
            </Form>
        </Modal>
    );
}
