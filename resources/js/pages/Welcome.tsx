import { usePage } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import { useEffect, useRef, useState } from 'react';

import { AppLogo } from '@/components/app-logo';

import sky from '../../images/sky.webp';

export default function Welcome() {
    const { name, auth } = usePage().props;

    return (
        <>
            <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-white text-zinc-500">
                <Terrain />

                <nav className="absolute top-6 right-6 flex gap-2">
                    {auth.user ? (
                        <Button href="/dashboard">Dashboard</Button>
                    ) : (
                        <>
                            <Button href="/login" variant="tertiary">
                                Log in
                            </Button>
                            <Button href="/register">Register</Button>
                        </>
                    )}
                </nav>

                <footer className="absolute inset-x-0 bottom-6 flex items-center justify-center gap-2 text-lg font-semibold">
                    <AppLogo width={24} />
                    {name}
                </footer>
            </div>
        </>
    );
}

/** Draws the WebGPU terrain, keeping the sky image for browsers without WebGPU. */
function Terrain() {
    const canvas = useRef<HTMLCanvasElement>(null);
    const [rendering, setRendering] = useState(false);

    useEffect(() => {
        let stop: (() => void) | undefined;
        let cancelled = false;

        import('../welcome/terrain')
            .then(({ renderTerrain }) => renderTerrain(canvas.current!))
            .then((dispose) => {
                if (cancelled) return dispose();
                stop = dispose;
                setRendering(true);
            })
            .catch(() => undefined);

        return () => {
            cancelled = true;
            stop?.();
        };
    }, []);

    return (
        <>
            {!rendering && (
                <div
                    className="absolute inset-0 bg-cover bg-top bg-no-repeat opacity-20"
                    style={{ backgroundImage: `url(${sky})` }}
                />
            )}
            <canvas ref={canvas} aria-hidden className="pointer-events-none absolute inset-0 size-full" />
        </>
    );
}
