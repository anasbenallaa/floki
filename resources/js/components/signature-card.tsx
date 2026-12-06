import { Button, Card, InlineStack, Text } from '@xco-agency/corex-ui';
import { useEffect, useRef } from 'react';
import SignaturePad from 'signature_pad';

import type { ImageValue } from '@/lib/organization-form';
import { penBlue, signatureImage } from '@/lib/signature-image';
import { useImageURL } from '@/lib/use-image-url';

interface Props {
    value: ImageValue;
    error?: string;
    onChange: (signature: File | null) => void;
}

export function SignatureCard({ value, error, onChange }: Props) {
    const saved = useImageURL(typeof value === 'string' ? value : null);

    return (
        <Card heading="Signature" tooltip="The default signature for this organization's documents.">
            <div className="relative h-44 overflow-hidden rounded-xl border border-neutral-300 bg-white">
                {saved ? (
                    <img src={saved} alt="Your signature" className="size-full object-contain px-6 py-5" />
                ) : (
                    <Pad empty={value === null} onDraw={onChange} />
                )}
            </div>
            <InlineStack gap="base" alignItems="center" justifyContent="space-between">
                <Text color={error ? 'critical' : 'subdued'} aria-live="polite">
                    {error ?? (saved ? 'Clear it to draw a new one.' : 'Sign with your mouse, finger or pen.')}
                </Text>
                <Button disabled={value === null} onClick={() => onChange(null)}>
                    Clear
                </Button>
            </InlineStack>
        </Card>
    );
}

function Pad({ empty, onDraw }: { empty: boolean; onDraw: (signature: File) => void }) {
    const canvasRef = useRef<HTMLCanvasElement>(null);
    const padRef = useRef<SignaturePad>(null);
    const onDrawRef = useRef(onDraw);

    useEffect(() => {
        onDrawRef.current = onDraw;
    });

    useEffect(() => {
        const canvas = canvasRef.current!;
        const pad = new SignaturePad(canvas, { penColor: penBlue, minWidth: 0.8, maxWidth: 2.6 });
        padRef.current = pad;

        pad.addEventListener('endStroke', async () => onDrawRef.current(await signatureImage(pad.toData())));

        // Resizing a canvas wipes it, so the strokes are drawn again...
        const observer = new ResizeObserver(() => {
            const scale = window.devicePixelRatio;

            canvas.width = canvas.offsetWidth * scale;
            canvas.height = canvas.offsetHeight * scale;
            canvas.getContext('2d')!.scale(scale, scale);
            pad.redraw();
        });
        observer.observe(canvas);

        return () => {
            observer.disconnect();
            pad.off();
        };
    }, []);

    useEffect(() => {
        if (empty) padRef.current?.clear();
    }, [empty]);

    return (
        <>
            <div aria-hidden className="absolute inset-x-6 bottom-10 border-b border-dashed border-neutral-300" />
            <canvas
                ref={canvasRef}
                role="img"
                aria-label="Draw your signature here"
                className="absolute inset-0 size-full cursor-crosshair touch-none"
            />
        </>
    );
}
