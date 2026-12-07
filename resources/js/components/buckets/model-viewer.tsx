import { Button, ProgressBar } from '@xco-agency/corex-ui';
import { useEffect, useRef, useState } from 'react';
import * as THREE from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import { OBJLoader } from 'three/addons/loaders/OBJLoader.js';
import { PLYLoader } from 'three/addons/loaders/PLYLoader.js';
import { STLLoader } from 'three/addons/loaders/STLLoader.js';

import { extensionOf, readFile } from '@/lib/buckets';

interface Props {
    name: string;
    /** Where what the file holds is read from. */
    url: string;
}

type State =
    | { status: 'loading'; progress: number }
    | { status: 'shown'; summary: string }
    | { status: 'failed'; message: string };

/** Shows a 3D model, like a scan in STL or PLY, to turn and zoom with the pointer. */
export default function ModelViewer({ name, url }: Props) {
    const stage = useRef<HTMLDivElement>(null);
    const resetView = useRef<() => void>(undefined);
    const [state, setState] = useState<State>({ status: 'loading', progress: 0 });

    useEffect(() => {
        const element = stage.current!;
        const loading = new AbortController();
        let release = () => {};

        readFile(url, loading.signal, (progress) => setState({ status: 'loading', progress }))
            .then(async (data) => {
                const model = await parse(extensionOf(name), data);
                if (loading.signal.aborted) return dispose(model);

                const viewer = show(element, model);
                release = viewer.release;
                resetView.current = viewer.reset;
                setState({ status: 'shown', summary: summarize(model) });
            })
            .catch((error: unknown) => {
                if (loading.signal.aborted) return;

                const message = error instanceof Error ? error.message : '';
                setState({ status: 'failed', message: message || "The model couldn't be shown." });
            });

        return () => {
            loading.abort();
            release();
        };
    }, [name, url]);

    return (
        <div className="relative h-[70dvh] min-h-72 overflow-hidden rounded-xl bg-linear-to-b from-neutral-100 to-neutral-200">
            <div ref={stage} className="absolute inset-0 touch-none" />
            {state.status === 'loading' && (
                <div className="absolute inset-x-0 top-1/2 mx-auto flex w-64 -translate-y-1/2 flex-col gap-2 text-center text-[13px] text-neutral-600">
                    <ProgressBar
                        accessibilityLabel={`Loading ${name}`}
                        value={Math.round(state.progress * 100)}
                        max={100}
                    />
                    Loading the model…
                </div>
            )}
            {state.status === 'failed' && (
                <p className="absolute inset-x-6 top-1/2 -translate-y-1/2 text-center text-[13px] text-red-800">
                    {state.message}
                </p>
            )}
            {state.status === 'shown' && (
                <>
                    <p className="pointer-events-none absolute bottom-3 left-3 rounded-md bg-white/80 px-2 py-1 text-[12px] leading-4 text-neutral-600">
                        {state.summary} · Drag to turn, scroll to zoom, right-drag to move
                    </p>
                    <div className="absolute top-3 right-3">
                        <Button size="slim" onClick={() => resetView.current?.()}>
                            Reset view
                        </Button>
                    </div>
                </>
            )}
        </div>
    );
}

async function parse(extension: string, data: ArrayBuffer): Promise<THREE.Object3D> {
    switch (extension) {
        case 'stl':
            return surface(new STLLoader().parse(data));
        case 'ply': {
            const geometry = new PLYLoader().parse(data);

            // A PLY without faces is a cloud of points, like a scan before it was meshed...
            return geometry.index ? surface(geometry) : cloud(geometry);
        }
        case 'obj':
            return new OBJLoader().parse(new TextDecoder().decode(data));
        case 'glb':
            return (await new GLTFLoader().parseAsync(data, '')).scene;
        default:
            throw new Error("This kind of model can't be shown.");
    }
}

function surface(geometry: THREE.BufferGeometry) {
    if (!geometry.hasAttribute('normal')) geometry.computeVertexNormals();
    const colored = geometry.hasAttribute('color');

    return new THREE.Mesh(
        geometry,
        new THREE.MeshStandardMaterial({
            color: colored ? 0xffffff : 0xe7e1d6,
            vertexColors: colored,
            roughness: 0.55,
            metalness: 0.05,
            side: THREE.DoubleSide,
        }),
    );
}

function cloud(geometry: THREE.BufferGeometry) {
    geometry.computeBoundingSphere();
    const colored = geometry.hasAttribute('color');

    return new THREE.Points(
        geometry,
        new THREE.PointsMaterial({
            color: colored ? 0xffffff : 0x6b7280,
            vertexColors: colored,
            size: (geometry.boundingSphere?.radius ?? 1) / 250,
        }),
    );
}

/** Tells how big a model is, like 245,112 triangles. */
function summarize(model: THREE.Object3D) {
    let triangles = 0;
    let points = 0;
    model.traverse((object) => {
        if (!(object instanceof THREE.Mesh || object instanceof THREE.Points)) return;

        const geometry: THREE.BufferGeometry = object.geometry;
        const count = geometry.index?.count ?? geometry.getAttribute('position').count;
        if (object instanceof THREE.Points) points += count;
        else triangles += Math.floor(count / 3);
    });

    const count = (amount: number, noun: string) => `${amount.toLocaleString('en-US')} ${noun}`;

    return triangles > 0 ? count(triangles, 'triangles') : count(points, 'points');
}

/** Puts the model on a stage in the element, facing the camera, and returns how to let it go. */
function show(element: HTMLElement, model: THREE.Object3D) {
    let renderer: THREE.WebGLRenderer;
    try {
        renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true });
    } catch {
        dispose(model);
        throw new Error("This browser can't show 3D models.");
    }
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    element.append(renderer.domElement);

    const scene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(40, 1, 0.01, 1000);
    const light = new THREE.DirectionalLight(0xffffff, 2.2);
    light.position.set(1, 1.5, 2);
    // The light comes from the camera, so the side in view is always lit...
    camera.add(light);
    scene.add(camera, new THREE.HemisphereLight(0xffffff, 0x9ca3af, 1.6), model);

    const box = new THREE.Box3().setFromObject(model);
    model.position.sub(box.getCenter(new THREE.Vector3()));
    const radius = box.getBoundingSphere(new THREE.Sphere()).radius || 1;
    const distance = (radius / Math.sin(THREE.MathUtils.degToRad(camera.fov / 2))) * 1.15;
    camera.near = radius / 100;
    camera.far = radius * 100;
    camera.position.set(0.35, 0.3, 1).normalize().multiplyScalar(distance);
    camera.updateProjectionMatrix();

    const render = () => renderer.render(scene, camera);
    const controls = new OrbitControls(camera, renderer.domElement);
    controls.addEventListener('change', render);
    controls.saveState();

    const resize = new ResizeObserver(() => {
        const { clientWidth: width, clientHeight: height } = element;
        if (width === 0 || height === 0) return;

        renderer.setSize(width, height);
        camera.aspect = width / height;
        camera.updateProjectionMatrix();
        render();
    });
    resize.observe(element);

    return {
        reset: () => controls.reset(),
        release: () => {
            resize.disconnect();
            controls.dispose();
            dispose(model);
            renderer.dispose();
            renderer.domElement.remove();
        },
    };
}

function dispose(model: THREE.Object3D) {
    model.traverse((object) => {
        if (!(object instanceof THREE.Mesh || object instanceof THREE.Points)) return;

        object.geometry.dispose();
        for (const material of [object.material].flat()) material.dispose();
    });
}
