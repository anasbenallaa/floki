import { DropZone } from '@xco-agency/corex-ui';
import { type ComponentRef, useRef } from 'react';

interface Props {
    label: string;
    /** Where the chosen image is. */
    url?: string;
    /** In megabytes. */
    limit: number;
    onChoose: (image: File) => void;
    onRefuse: (reason: string) => void;
}

/** A square that shows the chosen image, and lets another one be chosen or dropped on it. */
export function ImageDropZone({ label, url, limit, onChoose, onRefuse }: Props) {
    const dropZone = useRef<ComponentRef<typeof DropZone> & { value?: string }>(null);

    function choose(image: File) {
        // Without this, choosing the same file again later does nothing...
        if (dropZone.current) dropZone.current.value = '';

        if (image.size > limit * 1024 * 1024) {
            onRefuse(`This image is larger than ${limit} MB.`);
        } else {
            onChoose(image);
        }
    }

    return (
        <DropZone
            ref={dropZone}
            size="small"
            // Corex passes on its own accessibilityLabel under a name that Polaris doesn't read...
            {...{ accessibilitylabel: label }}
            accept="image/jpeg,image/png,image/gif,image/webp"
            onDrop={([image]) => image && choose(image)}
            onDropRejected={() => onRefuse("This file can't be used. Choose a JPG, PNG, GIF or WebP image.")}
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
    );
}
