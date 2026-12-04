import { useHttp } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import { useEffect, useEffectEvent, useState } from 'react';

import { ImageDropZone } from '@/components/image-drop-zone';

interface Props {
    label: string;
    /** The path of the image, which is empty without one. */
    value: string;
    /** Where images are uploaded to. */
    imagesURL: string;
    onChange: (value: string) => void;
}

export function ImageSetting({ label, value, imagesURL, onChange }: Props) {
    const http = useHttp<{ image: File | null }, { path: string }>({ image: null });
    const [refusal, setRefusal] = useState<string>();
    const error = refusal ?? http.errors.image;

    // The design can change while the image is uploaded...
    const use = useEffectEvent(onChange);
    useEffect(() => {
        if (http.response) use(http.response.path);
    }, [http.response]);

    function upload(image: File) {
        setRefusal(undefined);
        http.transform(() => ({ image }));
        http.post(imagesURL).catch(() => setRefusal("The image couldn't be uploaded. Please try again."));
    }

    return (
        <div className="flex items-center gap-3">
            <ImageDropZone
                label={`Choose ${label.toLowerCase()}`}
                url={value && `/${value}`}
                limit={10}
                onChoose={upload}
                onRefuse={setRefusal}
            />
            <div className="flex min-w-0 flex-1 flex-col items-start gap-1.5">
                <p aria-live="polite" className={`leading-4 ${error ? 'text-red-700' : 'text-neutral-600'}`}>
                    {http.processing ? 'Uploading…' : (error ?? 'Drop an image here, or click to choose one.')}
                </p>
                {value && (
                    <Button tone="critical" onClick={() => onChange('')}>
                        Remove
                    </Button>
                )}
            </div>
        </div>
    );
}
