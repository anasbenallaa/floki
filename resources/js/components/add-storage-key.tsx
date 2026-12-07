import { useForm } from '@inertiajs/react';
import { Modal } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';
import { type StorageKeyData, StorageKeyFields } from '@/components/storage-key-fields';

interface Props {
    open: boolean;
    onClose: () => void;
    /** The tags that other keys have, to choose from. */
    tags: string[];
}

export function AddStorageKey({ open, onClose, tags }: Props) {
    const form = useForm<StorageKeyData>({
        name: '',
        tag: '',
        endpoint: '',
        bucket: '',
        access_key_id: '',
        secret_access_key: '',
        notes: '',
    });
    const { name, access_key_id, secret_access_key } = form.data;
    const complete = name.trim() !== '' && access_key_id.trim() !== '' && secret_access_key !== '';

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (complete) form.post('/vault/storage-keys', { onSuccess: close });
    }

    return (
        <Modal
            heading="New storage key"
            open={open}
            onClose={close}
            primaryAction={{
                content: 'Save storage key',
                disabled: !complete,
                loading: form.processing,
                onAction: submit,
            }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <StorageKeyFields form={form} tags={tags} />
            </Form>
        </Modal>
    );
}
