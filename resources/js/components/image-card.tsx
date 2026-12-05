import { BlockStack, Button, Card, InlineStack, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { ImageDropZone } from '@/components/image-drop-zone';
import type { ImageValue } from '@/lib/organization-form';
import { useImageURL } from '@/lib/use-image-url';

interface Props {
    /** Like "Logo", for the heading and the buttons. */
    name: string;
    tooltip?: string;
    value: ImageValue;
    error?: string;
    onChange: (image: File | null) => void;
}

/** An image of the organization, which it chooses for itself. */
export function ImageCard({ name, tooltip, value, error, onChange }: Props) {
    const [refusal, setRefusal] = useState<string>();
    const message = refusal ?? error;
    const noun = name.toLowerCase();

    return (
        <Card heading={name} tooltip={tooltip}>
            <InlineStack gap="base" alignItems="center">
                <ImageDropZone
                    label={`Choose a ${noun}`}
                    url={useImageURL(value)}
                    limit={2}
                    onChoose={(image) => {
                        setRefusal(undefined);
                        onChange(image);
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
                                {`Remove ${noun}`}
                            </Button>
                        </InlineStack>
                    )}
                </BlockStack>
            </InlineStack>
        </Card>
    );
}
