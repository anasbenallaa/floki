import { BlockStack, Button, Card, InlineStack, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { ImageDropZone } from '@/components/image-drop-zone';
import type { ImageValue } from '@/lib/organization-form';
import { useImageURL } from '@/lib/use-image-url';

interface Props {
    value: ImageValue;
    error?: string;
    onChange: (logo: File | null) => void;
}

export function LogoCard({ value, error, onChange }: Props) {
    const [refusal, setRefusal] = useState<string>();
    const message = refusal ?? error;

    return (
        <Card heading="Logo">
            <InlineStack gap="base" alignItems="center">
                <ImageDropZone
                    label="Choose a logo"
                    url={useImageURL(value)}
                    limit={2}
                    onChoose={(logo) => {
                        setRefusal(undefined);
                        onChange(logo);
                    }}
                    onRefuse={setRefusal}
                />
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
