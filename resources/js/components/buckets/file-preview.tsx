import { Button, Drawer, EmptyState, Spinner } from '@xco-agency/corex-ui';
import { lazy, Suspense, useEffect, useState } from 'react';

import {
    type BucketFile,
    extensionOf,
    fileURLs,
    formatModified,
    formatSize,
    previewKind,
    readFile,
} from '@/lib/buckets';

// three.js is large, so only a model that's opened loads it...
const ModelViewer = lazy(() => import('@/components/buckets/model-viewer'));

/** Text bigger than this would be slow to show, and is rarely read in full anyway. */
const textLimit = 1_000_000;

interface Props {
    /** The storage's ref. */
    storage: string;
    bucket: string;
    /** The file to show, or nothing while the drawer is closed. */
    file?: BucketFile;
    onClose: () => void;
    onDelete: (file: BucketFile) => void;
}

/** Shows a file in a drawer, in the way that suits it: a picture, a PDF, a 3D model to turn, text, or a player. */
export function FilePreview({ storage, bucket, file, onClose, onDelete }: Props) {
    const [shown, setShown] = useState(file);

    // The file stays while the drawer closes...
    if (file && file !== shown) setShown(file);

    const urls = shown && fileURLs(storage, bucket, shown.path);

    return (
        <Drawer open={file !== undefined} onOpenChange={(open) => !open && onClose()} swipeable={false}>
            <Drawer.Content width="large-400">
                {shown && urls && (
                    <>
                        <Drawer.Header separator="divider">
                            <Drawer.Title>{shown.name}</Drawer.Title>
                            <Drawer.Description>
                                {formatSize(shown.size)} · {formatModified(shown.last_modified)}
                            </Drawer.Description>
                        </Drawer.Header>
                        <Drawer.Body>
                            <Preview key={shown.path} file={shown} urls={urls} />
                        </Drawer.Body>
                        <Drawer.Footer separator="divider">
                            <Button tone="critical" onClick={() => onDelete(shown)}>
                                Delete
                            </Button>
                            <Button href={urls.open} target="_blank">
                                Open in a new tab
                            </Button>
                            <Button variant="primary" href={urls.download}>
                                Download
                            </Button>
                        </Drawer.Footer>
                    </>
                )}
            </Drawer.Content>
        </Drawer>
    );
}

function Preview({ file, urls }: { file: BucketFile; urls: ReturnType<typeof fileURLs> }) {
    const kind = previewKind(file.name);

    switch (kind) {
        case 'image':
            return (
                <div className="flex min-h-60 items-center justify-center rounded-xl bg-neutral-100 p-4">
                    <img src={urls.open} alt={file.name} className="max-h-[70dvh] max-w-full object-contain" />
                </div>
            );
        case 'pdf':
            return (
                <iframe
                    src={urls.open}
                    title={file.name}
                    className="h-[75dvh] w-full rounded-xl border border-neutral-200"
                />
            );
        case 'video':
            return <video src={urls.open} controls className="max-h-[70dvh] w-full rounded-xl bg-black" />;
        case 'audio':
            return (
                <div className="rounded-xl bg-neutral-100 p-6">
                    <audio src={urls.open} controls className="w-full" />
                </div>
            );
        case 'model':
            return (
                <Suspense fallback={<Loading />}>
                    <ModelViewer name={file.name} url={urls.contents} />
                </Suspense>
            );
        case 'text':
            return file.size > textLimit ? (
                <NoPreview file={file} tooLarge />
            ) : (
                <TextPreview file={file} url={urls.contents} />
            );
        default:
            // A file without a known extension is often text, like a setting or a log...
            return file.size > 0 && file.size <= textLimit ? (
                <TextPreview file={file} url={urls.contents} />
            ) : (
                <NoPreview file={file} />
            );
    }
}

type TextState =
    | { status: 'loading' }
    | { status: 'shown'; text: string }
    | { status: 'binary' }
    | { status: 'failed'; message: string };

function TextPreview({ file, url }: { file: BucketFile; url: string }) {
    const [text, setText] = useState<TextState>({ status: 'loading' });

    useEffect(() => {
        const loading = new AbortController();

        readFile(url, loading.signal)
            .then((data) => setText(decode(data, extensionOf(file.name))))
            .catch((error: unknown) => {
                if (loading.signal.aborted) return;

                setText({ status: 'failed', message: error instanceof Error ? error.message : '' });
            });

        return () => loading.abort();
    }, [file.name, url]);

    switch (text.status) {
        case 'loading':
            return <Loading />;
        case 'binary':
            return <NoPreview file={file} />;
        case 'failed':
            return (
                <p className="py-10 text-center text-[13px] text-red-800">
                    {text.message || "The file couldn't be loaded."}
                </p>
            );
        case 'shown':
            return (
                <pre className="max-h-[75dvh] overflow-auto rounded-xl bg-neutral-50 p-4 font-mono text-[12px] leading-5 wrap-break-word whitespace-pre-wrap text-neutral-900">
                    {text.text}
                </pre>
            );
    }
}

/** Reads bytes as text, unless they're not, as with a file that only an app can read. */
function decode(data: ArrayBuffer, extension: string): TextState {
    let text: string;
    try {
        text = new TextDecoder('utf-8', { fatal: true }).decode(data);
    } catch {
        return { status: 'binary' };
    }
    if (text.includes('\0')) return { status: 'binary' };

    if (extension === 'json') {
        try {
            return { status: 'shown', text: JSON.stringify(JSON.parse(text), null, 2) };
        } catch {
            // Broken JSON is still worth reading as it is...
        }
    }

    return { status: 'shown', text };
}

function NoPreview({ file, tooLarge = false }: { file: BucketFile; tooLarge?: boolean }) {
    const extension = extensionOf(file.name);

    return (
        <EmptyState heading={tooLarge ? 'This file is too large to preview' : "This file can't be previewed"}>
            {tooLarge
                ? 'Download it to read it in full.'
                : `Download it to open it with an app that reads ${extension ? `.${extension} files` : 'it'}.`}
        </EmptyState>
    );
}

function Loading() {
    return (
        <div className="flex justify-center py-16">
            <Spinner size="base" accessibilityLabel="Loading the preview" />
        </div>
    );
}
