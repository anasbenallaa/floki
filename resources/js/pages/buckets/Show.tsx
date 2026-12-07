import { Link } from '@inertiajs/react';
import { Banner, Button, Card, EmptyState, Icon } from '@xco-agency/corex-ui';
import { type ReactNode, useState } from 'react';

import { type Deleting, DeleteItem } from '@/components/buckets/delete-item';
import { NewFolder } from '@/components/buckets/new-folder';
import { UploadFiles } from '@/components/buckets/upload-files';
import { Page } from '@/components/page';
import {
    type BucketFile,
    bucketURL,
    crumbs,
    formatModified,
    formatSize,
    itemURL,
    type KeyBuckets,
    type Listing,
} from '@/lib/buckets';

interface Props {
    storageKey: { id: number; name: string };
    bucket: string;
    /** The folder that's open, or nothing for the top of the bucket. */
    folder: string;
    listing: Listing;
    /** Why the storage couldn't list the folder. */
    problem: string;
    /** Every bucket, to switch to another one where the sidebar has no room. */
    buckets?: KeyBuckets[];
}

export default function Bucket({ storageKey, bucket, folder, listing, problem, buckets = [] }: Props) {
    const [dialog, setDialog] = useState<'upload' | 'folder'>();
    const [deleting, setDeleting] = useState<Deleting>();
    const base = `/buckets/${storageKey.id}/${encodeURIComponent(bucket)}`;
    const isEmpty = listing.folders.length === 0 && listing.files.length === 0;
    const views = buckets.flatMap((group) =>
        group.buckets.map((name) => ({
            label: name,
            href: bucketURL(group.key, name),
            active: group.key === storageKey.id && name === bucket,
        })),
    );

    return (
        <Page
            heading="Buckets"
            views={views}
            inlineSize="large"
            primaryAction={{ label: 'Upload', phoneIcon: 'upload', onClick: () => setDialog('upload') }}
            secondaryActions={[{ label: 'New folder', icon: 'folder-add', onClick: () => setDialog('folder') }]}
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-4 max-md:pt-2 md:pr-3">
                <Breadcrumbs storageKey={storageKey.id} bucket={bucket} folder={folder} />
                {problem ? (
                    <Banner tone="critical" heading="The folder couldn't be listed">
                        {problem}
                    </Banner>
                ) : isEmpty ? (
                    <Card>
                        <EmptyState
                            heading={folder ? 'This folder is empty' : 'This bucket is empty'}
                            action={<Button onClick={() => setDialog('upload')}>Upload files</Button>}
                        >
                            Upload files here, or make a folder to keep them in.
                        </EmptyState>
                    </Card>
                ) : (
                    <Card padding="none">
                        <ul className="grid grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] gap-x-1 gap-y-3 p-3 sm:p-4">
                            {listing.folders.map((item) => (
                                <Tile
                                    key={item.path}
                                    name={item.name}
                                    icon={<FolderIcon />}
                                    href={bucketURL(storageKey.id, bucket, item.path)}
                                    onDelete={() =>
                                        setDeleting({
                                            kind: 'folder',
                                            name: item.name,
                                            href: itemURL(storageKey.id, bucket, 'folders', item.path),
                                        })
                                    }
                                />
                            ))}
                            {listing.files.map((file) => {
                                const href = itemURL(storageKey.id, bucket, 'files', file.path);

                                return (
                                    <Tile
                                        key={file.path}
                                        name={file.name}
                                        title={`${file.name}\n${formatSize(file.size)} · ${formatModified(file.last_modified)}`}
                                        icon={<FileIcon file={file} href={href} />}
                                        href={href}
                                        opensElsewhere
                                        onDelete={() => setDeleting({ kind: 'file', name: file.name, href })}
                                    />
                                );
                            })}
                        </ul>
                        {listing.next && (
                            <div className="border-t border-neutral-200 px-4 py-3">
                                <Button
                                    href={`${bucketURL(storageKey.id, bucket, folder)}${folder ? '&' : '?'}after=${encodeURIComponent(listing.next)}`}
                                >
                                    Next 1,000
                                </Button>
                            </div>
                        )}
                    </Card>
                )}
            </div>
            {/* A new folder starts the dialogs over, so they don't keep what was written for another... */}
            <UploadFiles
                key={`upload-${folder}`}
                href={`${base}/files`}
                folder={folder}
                open={dialog === 'upload'}
                onClose={() => setDialog(undefined)}
            />
            <NewFolder
                key={`folder-${folder}`}
                href={`${base}/folders`}
                folder={folder}
                open={dialog === 'folder'}
                onClose={() => setDialog(undefined)}
            />
            <DeleteItem item={deleting} onClose={() => setDeleting(undefined)} />
        </Page>
    );
}

function Breadcrumbs({ storageKey, bucket, folder }: { storageKey: number; bucket: string; folder: string }) {
    const path = crumbs(folder);

    return (
        <nav aria-label="Folders" className="text-[13px] leading-5">
            <ol className="flex flex-wrap items-center gap-1 text-neutral-500">
                <li>
                    <Crumb href={bucketURL(storageKey, bucket)} isCurrent={path.length === 0}>
                        {bucket}
                    </Crumb>
                </li>
                {path.map((crumb, index) => (
                    <li key={crumb.path} className="flex items-center gap-1">
                        <Icon source="chevron-right" color="subdued" />
                        <Crumb href={bucketURL(storageKey, bucket, crumb.path)} isCurrent={index === path.length - 1}>
                            {crumb.name}
                        </Crumb>
                    </li>
                ))}
            </ol>
        </nav>
    );
}

function Crumb({ href, isCurrent, children }: { href: string; isCurrent: boolean; children: ReactNode }) {
    if (isCurrent) {
        return (
            <span aria-current="page" className="px-1 font-medium text-neutral-950">
                {children}
            </span>
        );
    }

    return (
        <Link href={href} className="focus-ring rounded-md px-1 hover:text-neutral-950 hover:underline">
            {children}
        </Link>
    );
}

interface TileProps {
    name: string;
    /** What the pointer shows over the tile, when the name isn't enough. */
    title?: string;
    icon: ReactNode;
    href: string;
    /** Files open straight from the storage, in a tab of their own. */
    opensElsewhere?: boolean;
    onDelete: () => void;
}

/** A folder or file as a big icon with its name below, like the icon view of a file manager. */
function Tile({ name, title = name, icon, href, opensElsewhere = false, onDelete }: TileProps) {
    const className =
        'focus-ring flex h-full flex-col items-center gap-1.5 rounded-xl px-1.5 pt-2 pb-1.5 text-center hover:bg-neutral-100';
    const contents = (
        <>
            <span className="flex h-16 items-end justify-center">{icon}</span>
            <span className="line-clamp-2 text-[12px] leading-4 break-all text-neutral-950">{name}</span>
        </>
    );

    return (
        <li className="group relative">
            {opensElsewhere ? (
                <a href={href} target="_blank" rel="noopener" title={title} className={className}>
                    {contents}
                </a>
            ) : (
                <Link href={href} title={title} className={className}>
                    {contents}
                </Link>
            )}
            {/* Touch screens have no pointer to show it with... */}
            <div className="absolute top-0.5 right-0.5 opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100">
                <Button
                    variant="tertiary"
                    tone="critical"
                    icon="delete"
                    accessibilityLabel={`Delete ${name}`}
                    onClick={onDelete}
                />
            </div>
        </li>
    );
}

function FolderIcon() {
    return (
        <svg viewBox="0 0 80 64" aria-hidden="true" className="h-14 w-18 drop-shadow-sm">
            <path d="M3 9a4 4 0 0 1 4-4h21l6 6h39a4 4 0 0 1 4 4v42a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4Z" fill="#3f9fe6" />
            <rect x="3" y="17" width="74" height="44" rx="4" fill="#6cbdf4" />
            <rect x="3" y="17" width="74" height="2" rx="1" fill="#a6daf9" />
        </svg>
    );
}

const imageExtensions = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'avif', 'svg', 'bmp'];

/** A picture shows itself, and other files a page with their extension. */
function FileIcon({ file, href }: { file: BucketFile; href: string }) {
    const [isBroken, setIsBroken] = useState(false);
    const extension = file.name.includes('.') ? (file.name.split('.').at(-1)?.toLowerCase() ?? '') : '';

    if (imageExtensions.includes(extension) && !isBroken) {
        return (
            <img
                src={href}
                alt=""
                loading="lazy"
                onError={() => setIsBroken(true)}
                className="max-h-16 max-w-22 rounded-[3px] bg-white object-contain shadow-sm ring-1 ring-black/10"
            />
        );
    }

    return (
        <span className="relative flex">
            <svg viewBox="0 0 48 60" aria-hidden="true" className="h-15 w-12 drop-shadow-sm">
                <path d="M2 4a3 3 0 0 1 3-3h26l15 15v40a3 3 0 0 1-3 3H5a3 3 0 0 1-3-3Z" fill="#fff" stroke="#d4d4d4" />
                <path d="M31 1v12a3 3 0 0 0 3 3h12" fill="#f4f4f5" stroke="#d4d4d4" />
            </svg>
            {extension && extension.length <= 5 && (
                <span className="absolute inset-x-0 bottom-2 text-center text-[9px] leading-3 font-semibold tracking-wide text-neutral-500 uppercase">
                    {extension}
                </span>
            )}
        </span>
    );
}
