import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';

interface Props {
    cloudflareToken: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteCloudflareToken({ cloudflareToken, open, onClose }: Props) {
    const form = useForm({});

    return (
        <ConfirmDialog
            title="Delete this Cloudflare token?"
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/vault/cloudflare-tokens/${cloudflareToken.id}`)}
            message={`${cloudflareToken.name} is deleted from the vault, and its buckets leave Buckets. This can't be undone, and the token keeps working until you delete it in Cloudflare.`}
        />
    );
}
