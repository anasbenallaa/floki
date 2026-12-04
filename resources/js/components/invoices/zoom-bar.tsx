import { Clickable, Tooltip } from '@xco-agency/corex-ui';

import { IconButton } from '@/components/invoices/icon-button';

interface Props {
    zoom: number;
    zoomIn?: () => void;
    zoomOut?: () => void;
    fit: () => void;
}

export function ZoomBar({ zoom, zoomIn, zoomOut, fit }: Props) {
    const percentage = `${Math.round(zoom * 100)}%`;

    return (
        <div
            role="group"
            aria-label="Zoom"
            className="absolute right-3 bottom-3 z-30 flex items-center rounded-full bg-white p-0.5 shadow-md ring-1 ring-black/8"
        >
            <IconButton label="Zoom out" icon="minus" disabled={!zoomOut} onClick={zoomOut} />
            <Tooltip content="Fit to the screen">
                <Clickable
                    accessibilityLabel={`${percentage}, fit to the screen`}
                    borderRadius="large-200"
                    onClick={fit}
                >
                    <div className="flex h-8 w-11 items-center justify-center font-medium tabular-nums">
                        {percentage}
                    </div>
                </Clickable>
            </Tooltip>
            <IconButton label="Zoom in" icon="plus" disabled={!zoomIn} onClick={zoomIn} />
        </div>
    );
}
