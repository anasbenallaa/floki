import { useForm } from '@inertiajs/react';
import { BlockStack, Button, Card, DropZone, InlineStack, Text } from '@xco-agency/corex-ui';
import { type ComponentRef, useRef } from 'react';

import { squareImage } from '@/lib/square-image';
import type { User } from '@/types';

// Corex passes on its own accessibilityLabel under a name that Polaris doesn't read...
const accessibleName = { accessibilitylabel: 'Choose a photo' };

export function ProfilePhoto({ user }: { user: User }) {
    const dropZone = useRef<ComponentRef<typeof DropZone> & { value?: string }>(null);
    const form = useForm<{ avatar: File | null }>({ avatar: null });
    const error = form.errors.avatar;

    function refuse() {
        form.setError('avatar', "This file can't be used. Choose a JPG, PNG, GIF or WebP image.");
    }

    async function upload(file: File) {
        // Without this, choosing the same file again later does nothing...
        if (dropZone.current) dropZone.current.value = '';

        form.clearErrors();

        try {
            const avatar = await squareImage(file);

            form.transform(() => ({ avatar }));
            form.post('/settings/avatar', { preserveScroll: true });
        } catch {
            refuse();
        }
    }

    return (
        <Card heading="Photo" description="Shown next to your name in the sidebar.">
            <InlineStack gap="base" alignItems="center">
                <DropZone
                    ref={dropZone}
                    size="small"
                    {...accessibleName}
                    accept="image/*"
                    disabled={form.processing}
                    onDrop={([file]) => file && void upload(file)}
                    onDropRejected={refuse}
                >
                    {user.avatar_path ? (
                        <img
                            src={`/${user.avatar_path}`}
                            alt=""
                            draggable={false}
                            className={`absolute -inset-px size-[calc(100%+2px)] max-w-none rounded-xl object-cover [corner-shape:superellipse(1.333)] transition-opacity ${form.processing ? 'opacity-50' : ''}`}
                        />
                    ) : undefined}
                </DropZone>
                <BlockStack gap="small">
                    <Text color={error ? 'critical' : 'subdued'} aria-live="polite">
                        {error ?? 'Drop an image on the square, or click it to choose one.'}
                    </Text>
                    {user.avatar_path && (
                        <InlineStack>
                            <Button
                                tone="critical"
                                disabled={form.processing}
                                onClick={() => form.delete('/settings/avatar', { preserveScroll: true })}
                            >
                                Remove photo
                            </Button>
                        </InlineStack>
                    )}
                </BlockStack>
            </InlineStack>
        </Card>
    );
}
