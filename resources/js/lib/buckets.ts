/** The buckets that a storage key opens: its own, or every bucket of an account for a key without one. */
export interface KeyBuckets {
    key: number;
    name: string;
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
