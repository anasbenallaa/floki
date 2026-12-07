import { useForm } from '@inertiajs/react';
import { Modal } from '@xco-agency/corex-ui';

import {
    type CloudflareTokenData,
    CloudflareTokenFields,
    newCloudflareToken,
} from '@/components/cloudflare-token-fields';
import { Form } from '@/components/form';

interface Props {
    open: boolean;
    onClose: () => void;
    /** The tags of the storage keys and other tokens, to choose from. */
    tags: string[];
}

export function AddCloudflareToken({ open, onClose, tags }: Props) {
    const form = useForm<CloudflareTokenData>(newCloudflareToken);
    const complete = form.data.name.trim() !== '' && form.data.token.trim() !== '';

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (complete) form.post('/vault/cloudflare-tokens', { onSuccess: close });
    }

    return (
        <Modal
            heading="New Cloudflare token"
            open={open}
            onClose={close}
            primaryAction={{
                content: 'Save Cloudflare token',
                disabled: !complete,
                loading: form.processing,
                onAction: submit,
            }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <CloudflareTokenFields form={form} tags={tags} />
            </Form>
        </Modal>
    );
}
