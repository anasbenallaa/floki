import { useForm } from '@inertiajs/react';
import { DropZone, Modal, ProgressBar, Text } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';
import { formatSize } from '@/lib/buckets';

interface Props {
    /** Where the files go, like /buckets/1/backups/files. */
    href: string;
    folder: string;
    open: boolean;
    onClose: () => void;
}

const most = 20;

export function UploadFiles({ href, folder, open, onClose }: Props) {
    const form = useForm({ folder, files: [] as File[] });
    const { files } = form.data;
    const size = files.reduce((total, file) => total + file.size, 0);

    function close() {
        if (form.processing) return;

        onClose();
        form.resetAndClearErrors();
    }

    function choose(chosen: File[]) {
        form.clearErrors();
        form.setData('files', [...files, ...chosen].slice(0, most));
    }

    function submit() {
        form.transform((data) => ({ ...data, folder }));
        // The folder starts over from its first page, and its infinite scroll with it.
        form.post(href, { forceFormData: true, preserveScroll: true, preserveState: 'errors', onSuccess: close });
    }

    const error = Object.entries(form.errors).find(([field]) => field.startsWith('files'))?.[1];

    return (
        <Modal
            heading={folder ? `Upload to ${folder.split('/').at(-1)}` : 'Upload files'}
            open={open}
            onClose={close}
            primaryAction={{
                content: 'Upload',
                loading: form.processing,
                disabled: files.length === 0,
                onAction: submit,
            }}
            secondaryActions={[{ content: 'Cancel', disabled: form.processing, onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <DropZone label="Files" multiple onDrop={choose} error={error} />
                {files.length > 0 && (
                    <ul className="flex flex-col divide-y divide-neutral-200 rounded-xl border border-neutral-200 text-[13px] leading-5">
                        {files.map((file, index) => (
                            <li key={`${file.name}-${index}`} className="flex items-center gap-3 px-3 py-2">
                                <span className="min-w-0 flex-1 truncate text-neutral-950">{file.name}</span>
                                <span className="text-neutral-500 tabular-nums">{formatSize(file.size)}</span>
                            </li>
                        ))}
                    </ul>
                )}
                {form.progress ? (
                    <ProgressBar accessibilityLabel="Uploading" value={form.progress.percentage ?? 0} max={100} />
                ) : (
                    <Text color="subdued" aria-live="polite">
                        {files.length === 0
                            ? `Up to ${most} files and 500 MB at a time. A file with the same name is replaced.`
                            : `${files.length} ${files.length === 1 ? 'file' : 'files'}, ${formatSize(size)}`}
                    </Text>
                )}
            </Form>
        </Modal>
    );
}
