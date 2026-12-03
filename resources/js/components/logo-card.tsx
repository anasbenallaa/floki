import { BlockStack, Button, Card, DropZone, InlineStack, Text } from '@xco-agency/corex-ui';
import { type ComponentRef, useRef, useState } from 'react';

import type { ImageValue } from '@/lib/organization-form';
import { useImageURL } from '@/lib/use-image-url';

// Corex passes on its own accessibilityLabel under a name that Polaris doesn't read...
const accessibleName = { accessibilitylabel: 'Choose a logo' };

interface Props {
    value: ImageValue;
    error?: string;
    onChange: (logo: File | null) => void;
}

export function LogoCard({ value, error, onChange }: Props) {
    const dropZone = useRef<ComponentRef<typeof DropZone> & { value?: string }>(null);
    const [refused, setRefused] = useState(false);
    const url = useImageURL(value);
    const message = refused ? "This file can't be used. Choose a JPG, PNG, GIF or WebP image." : error;

    function choose(file: File) {
        // Without this, choosing the same file again later does nothing...
        if (dropZone.current) dropZone.current.value = '';

        setRefused(false);
        onChange(file);
    }

    return (
        <Card heading="Logo">
            <InlineStack gap="base" alignItems="center">
                <DropZone
                    ref={dropZone}
                    size="small"
                    {...accessibleName}
                    accept="image/jpeg,image/png,image/gif,image/webp"
                    onDrop={([file]) => file && choose(file)}
                    onDropRejected={() => setRefused(true)}
                >
                    {url ? (
                        <img
                            src={url}
                            alt=""
                            draggable={false}
                            className="absolute -inset-px size-[calc(100%+2px)] max-w-none rounded-xl border border-neutral-300 bg-white object-contain p-1.5 [corner-shape:superellipse(1.333)]"
                        />
                    ) : undefined}
                </DropZone>
                <BlockStack gap="small">
                    <Text color={message ? 'critical' : 'subdued'} aria-live="polite">
                        {message ?? 'Drop an image on the square, or click it to choose one. Up to 2 MB.'}
                    </Text>
                    {value && (
                        <InlineStack>
                            <Button tone="critical" onClick={() => onChange(null)}>
                                Remove logo
                            </Button>
                        </InlineStack>
                    )}
                </BlockStack>
            </InlineStack>
        </Card>
    );
}
