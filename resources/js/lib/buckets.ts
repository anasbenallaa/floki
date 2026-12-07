/** The buckets that a storage key opens: its own, or every bucket of an account for a key without one. */
export interface KeyBuckets {
    key: number;
    name: string;
    /** Groups the buckets of keys that share it in the sidebar. */
    tag: string | null;
    buckets: string[];
    /** Why the buckets of an account couldn't be listed. */
    problem: string;
}

export interface BucketFolder {
    is_folder: true;
    name: string;
    path: string;
}

export interface BucketFile {
    is_folder: false;
    name: string;
    path: string;
    size: number;
    last_modified: string;
}

/** The folders and files of a folder, in the storage's order, which grows by a page as the user scrolls to its end. */
export interface Listing {
    data: (BucketFolder | BucketFile)[];
}

/** Keeps the slashes of a path readable in an address. */
const query = (name: string, path: string) => `${name}=${path.split('/').map(encodeURIComponent).join('/')}`;

/** The page of a folder in a bucket, or of the bucket itself. */
export function bucketURL(key: number, bucket: string, folder = '') {
    const page = `/buckets/${key}/${encodeURIComponent(bucket)}`;

    return folder ? `${page}?${query('folder', folder)}` : page;
}

/** Where a file opens, or where a file or folder is deleted. */
export function itemURL(key: number, bucket: string, kind: 'files' | 'folders', path: string) {
    return `/buckets/${key}/${encodeURIComponent(bucket)}/${kind}?${query('path', path)}`;
}

/** The links of a file: to show it, to save it, and to read what it holds in the page. */
export function fileURLs(key: number, bucket: string, path: string) {
    const open = itemURL(key, bucket, 'files', path);

    return {
        open,
        download: `${open}&download=1`,
        contents: `/buckets/${key}/${encodeURIComponent(bucket)}/files/contents?${query('path', path)}`,
    };
}

export type PreviewKind = 'image' | 'pdf' | 'video' | 'audio' | 'model' | 'text' | 'other';

const extensions: Record<Exclude<PreviewKind, 'other'>, string[]> = {
    image: ['jpg', 'jpeg', 'png', 'gif', 'webp', 'avif', 'svg', 'bmp', 'ico'],
    pdf: ['pdf'],
    video: ['mp4', 'webm', 'mov', 'm4v', 'ogv'],
    audio: ['mp3', 'wav', 'ogg', 'oga', 'm4a', 'aac', 'flac', 'opus'],
    model: ['stl', 'ply', 'obj', 'glb'],
    text: [
        'txt',
        'md',
        'csv',
        'tsv',
        'log',
        'json',
        'xml',
        'yml',
        'yaml',
        'toml',
        'ini',
        'conf',
        'env',
        'sql',
        'html',
        'css',
        'js',
        'jsx',
        'ts',
        'tsx',
        'go',
        'py',
        'rb',
        'php',
        'sh',
        'java',
        'c',
        'h',
        'cpp',
        'rs',
    ],
};

/** The extension of a file's name in lowercase, or nothing without one. */
export function extensionOf(name: string) {
    const dot = name.lastIndexOf('.');

    return dot > 0 ? name.slice(dot + 1).toLowerCase() : '';
}

/** How the browser can show a file, from its extension. */
export function previewKind(name: string): PreviewKind {
    const extension = extensionOf(name);
    const kind = Object.entries(extensions).find(([, names]) => names.includes(extension))?.[0];

    return (kind as PreviewKind | undefined) ?? 'other';
}

/** Reads what a file holds through the app, telling how much of it has come. */
export async function readFile(url: string, signal: AbortSignal, onProgress?: (fraction: number) => void) {
    const response = await fetch(url, { signal, headers: { Accept: 'application/json' } });
    if (!response.ok) {
        const answer = await response.json().catch(() => undefined);

        throw new Error(answer?.message ?? "The file couldn't be loaded.");
    }

    const total = Number(response.headers.get('Content-Length'));
    if (!response.body || !total || !onProgress) return response.arrayBuffer();

    const reader = response.body.getReader();
    const chunks: Uint8Array[] = [];
    let received = 0;
    for (let read = await reader.read(); !read.done; read = await reader.read()) {
        chunks.push(read.value);
        received += read.value.length;
        onProgress(Math.min(received / total, 1));
    }

    const bytes = new Uint8Array(received);
    let offset = 0;
    for (const chunk of chunks) {
        bytes.set(chunk, offset);
        offset += chunk.length;
    }

    return bytes.buffer;
}

/** The folders that lead to a folder, from the top of the bucket. */
export function crumbs(folder: string) {
    const names = folder ? folder.split('/') : [];

    return names.map((name, index) => ({ name, path: names.slice(0, index + 1).join('/') }));
}

const units = ['B', 'KB', 'MB', 'GB', 'TB'];

/** Writes a size like 2.4 MB. */
export function formatSize(bytes: number) {
    const unit = Math.min(Math.floor(Math.log(Math.max(bytes, 1)) / Math.log(1000)), units.length - 1);
    const amount = bytes / 1000 ** unit;

    return `${unit === 0 ? amount : amount.toLocaleString('en-US', { maximumFractionDigits: 1 })} ${units[unit]}`;
}

/** Writes when a file changed, like Dec 2, 2026, 8:30 AM. */
export function formatModified(time: string) {
    return new Date(time).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' });
}
