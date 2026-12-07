import { InfiniteScroll, Link } from '@inertiajs/react';
import { Banner, Button, Card, EmptyState, Icon, Spinner } from '@xco-agency/corex-ui';
import { type MouseEvent, type ReactNode, useState } from 'react';

import { type Deleting, DeleteItem } from '@/components/buckets/delete-item';
import { FilePreview } from '@/components/buckets/file-preview';
import { NewFolder } from '@/components/buckets/new-folder';
import { UploadFiles } from '@/components/buckets/upload-files';
import { Page } from '@/components/page';
import {
    type BucketFile,
    bucketURL,
    crumbs,
    extensionOf,
    formatModified,
    formatSize,
    itemURL,
    type Listing,
    previewKind,
} from '@/lib/buckets';

interface Props {
    storageKey: { id: number; name: string };
    bucket: string;
    /** The folder that's open, or nothing for the top of the bucket. */
    folder: string;
    listing: Listing;
    /** Why the storage couldn't list the folder. */
    problem: string;
}

export default function Bucket({ storageKey, bucket, folder, listing, problem }: Props) {
    const [dialog, setDialog] = useState<'upload' | 'folder'>();
    const [deleting, setDeleting] = useState<Deleting>();
    const [previewing, setPreviewing] = useState<BucketFile>();
    const base = `/buckets/${storageKey.id}/${encodeURIComponent(bucket)}`;

    return (
        <Page
            heading="Buckets"
            accessory={<Breadcrumbs storageKey={storageKey.id} bucket={bucket} folder={folder} />}
            inlineSize="large"
            primaryAction={{ label: 'Upload', phoneIcon: 'upload', onClick: () => setDialog('upload') }}
            secondaryActions={[{ label: 'New folder', icon: 'folder-add', onClick: () => setDialog('folder') }]}
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-4 max-md:pt-2 md:pr-3">
                {problem && (
                    <Banner tone="critical" heading="The folder couldn't be listed">
                        {problem}
                    </Banner>
                )}
                {listing.data.length > 0 ? (
                    <Card padding="none">
                        {/* The address keeps no page, as one opened later would start the folder partway through. */}
                        <InfiniteScroll
                            data="listing"
                            as="ul"
                            buffer={600}
                            preserveUrl
                            loading={
                                <div className="flex justify-center pb-4">
                                    <Spinner size="base" accessibilityLabel="Loading more" />
                                </div>
                            }
                            className="grid grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] gap-x-1 gap-y-3 p-3 sm:p-4"
                        >
                            {listing.data.map((entry) => {
                                if (entry.is_folder) {
                                    return (
                                        <Tile
                                            key={entry.path}
                                            name={entry.name}
                                            icon={<FolderIcon />}
                                            href={bucketURL(storageKey.id, bucket, entry.path)}
                                            onDelete={() =>
                                                setDeleting({
                                                    kind: 'folder',
                                                    name: entry.name,
                                                    href: itemURL(storageKey.id, bucket, 'folders', entry.path),
                                                })
                                            }
                                        />
                                    );
                                }

                                const href = itemURL(storageKey.id, bucket, 'files', entry.path);

                                return (
                                    <Tile
                                        key={entry.path}
                                        name={entry.name}
                                        title={`${entry.name}\n${formatSize(entry.size)} · ${formatModified(entry.last_modified)}`}
                                        icon={<FileIcon file={entry} href={href} />}
                                        href={href}
                                        onOpen={() => setPreviewing(entry)}
                                        onDelete={() => setDeleting({ kind: 'file', name: entry.name, href })}
                                    />
                                );
                            })}
                        </InfiniteScroll>
                    </Card>
                ) : (
                    !problem && (
                        <Card>
                            <EmptyState
                                heading={folder ? 'This folder is empty' : 'This bucket is empty'}
                                action={<Button onClick={() => setDialog('upload')}>Upload files</Button>}
                            >
                                Upload files here, or make a folder to keep them in.
                            </EmptyState>
                        </Card>
                    )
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
            <FilePreview
                storageKey={storageKey.id}
                bucket={bucket}
                file={previewing}
                onClose={() => setPreviewing(undefined)}
                onDelete={(file) => {
                    setPreviewing(undefined);
                    setDeleting({
                        kind: 'file',
                        name: file.name,
                        href: itemURL(storageKey.id, bucket, 'files', file.path),
                    });
                }}
            />
            <DeleteItem item={deleting} onClose={() => setDeleting(undefined)} />
        </Page>
    );
}

/** The bucket and the folders that lead to the open one, after the heading. */
function Breadcrumbs({ storageKey, bucket, folder }: { storageKey: number; bucket: string; folder: string }) {
    const path = [{ name: bucket, path: '' }, ...crumbs(folder)];

    return (
        <nav aria-label="Folders" className="min-w-0">
            <ol className="flex min-w-0 items-center text-neutral-500">
                {path.map((crumb, index) => {
                    const isCurrent = index === path.length - 1;

                    return (
                        // Phones have room for the folder and the one it's in...
                        <li
                            key={crumb.path}
                            className={`flex min-w-0 items-center ${index < path.length - 2 ? 'max-sm:hidden' : ''}`}
                        >
                            <span className="shrink-0 opacity-60">
                                <Icon source="chevron-right" color="subdued" />
                            </span>
                            {isCurrent ? (
                                <span aria-current="page" className="truncate px-1 font-medium text-neutral-950">
                                    {crumb.name}
                                </span>
                            ) : (
                                <Link
                                    href={bucketURL(storageKey, bucket, crumb.path)}
                                    className="focus-ring truncate rounded-md px-1 hover:text-neutral-950"
                                >
                                    {crumb.name}
                                </Link>
                            )}
                        </li>
                    );
                })}
            </ol>
        </nav>
    );
}

interface TileProps {
    name: string;
    /** What the pointer shows over the tile, when the name isn't enough. */
    title?: string;
    icon: ReactNode;
    href: string;
    /** Files open in a preview, unless a key that opens links elsewhere is held. */
    onOpen?: () => void;
    onDelete: () => void;
}

/** A folder or file as a big icon with its name below, like the icon view of a file manager. */
function Tile({ name, title = name, icon, href, onOpen, onDelete }: TileProps) {
    const className =
        'focus-ring flex h-full flex-col items-center gap-1.5 rounded-xl px-1.5 pt-2 pb-1.5 text-center hover:bg-neutral-100';
    const contents = (
        <>
            <span className="flex h-16 items-end justify-center">{icon}</span>
            <span className="line-clamp-2 text-[12px] leading-4 break-all text-neutral-950">{name}</span>
        </>
    );

    function open(event: MouseEvent<HTMLAnchorElement>) {
        if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;

        event.preventDefault();
        onOpen?.();
    }

    return (
        <li className="group relative">
            {onOpen ? (
                <a href={href} title={title} onClick={open} className={className}>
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
        <svg viewBox="0 0 80 64" aria-hidden="true" className="h-14 w-18 shrink-0">
            <path d="M3 9a4 4 0 0 1 4-4h21l6 6h39a4 4 0 0 1 4 4v42a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4Z" fill="#3f9fe6" />
            <rect x="3" y="17" width="74" height="44" rx="4" fill="#6cbdf4" />
            <rect x="3" y="17" width="74" height="2" rx="1" fill="#a6daf9" />
        </svg>
    );
}

/** A picture shows itself, and other files a page with their extension. */
function FileIcon({ file, href }: { file: BucketFile; href: string }) {
    const [isBroken, setIsBroken] = useState(false);
    const extension = extensionOf(file.name);

    if (previewKind(file.name) === 'image' && !isBroken) {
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
            <svg viewBox="0 0 48 60" aria-hidden="true" className="h-15 w-12 shrink-0">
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
