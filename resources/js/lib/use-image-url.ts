import { useEffect, useState } from 'react';

import type { ImageValue } from '@/lib/organization-form';

/** Where to load an image from, whether it's saved or still only in the browser. */
export function useImageURL(image: ImageValue) {
    const [preview, setPreview] = useState<string>();

    useEffect(() => {
        if (!(image instanceof File)) return;

        const url = URL.createObjectURL(image);
        setPreview(url);

        return () => {
            URL.revokeObjectURL(url);
            setPreview(undefined);
        };
    }, [image]);

    return typeof image === 'string' ? `/${image}` : preview;
}
