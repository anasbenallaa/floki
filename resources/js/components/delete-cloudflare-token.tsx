import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

interface Props {
    cloudflareToken: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteCloudflareToken({ cloudflareToken, open, onClose }: Props) {
    const form = useForm({});

    return (
        <Modal
            heading="Delete this Cloudflare token?"
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/vault/cloudflare-tokens/${cloudflareToken.id}`),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                {cloudflareToken.name} is deleted from the vault, and its buckets leave Buckets. This can't be undone,
                and the token keeps working until you delete it in Cloudflare.
            </Text>
        </Modal>
    );
}
