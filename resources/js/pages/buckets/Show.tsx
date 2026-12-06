import { Link } from '@inertiajs/react';
import { Banner, BlockStack, Button, Card, Clickable, EmptyState, Icon, type IconType } from '@xco-agency/corex-ui';
import { type ReactNode, useState } from 'react';

import { type Deleting, DeleteItem } from '@/components/buckets/delete-item';
import { NewFolder } from '@/components/buckets/new-folder';
import { UploadFiles } from '@/components/buckets/upload-files';
import { Page } from '@/components/page';
import { bucketURL, crumbs, formatModified, formatSize, itemURL, type Listing } from '@/lib/buckets';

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
    const base = `/buckets/${storageKey.id}/${encodeURIComponent(bucket)}`;
    const isEmpty = listing.folders.length === 0 && listing.files.length === 0;

    return (
        <Page
            heading={bucket}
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
                ) : (
                    <Card padding="none">
                        {isEmpty ? (
                            <EmptyState
                                heading={folder ? 'This folder is empty' : 'This bucket is empty'}
                                action={<Button onClick={() => setDialog('upload')}>Upload files</Button>}
                            >
                                Upload files here, or make a folder to keep them in.
                            </EmptyState>
                        ) : (
                            <BlockStack>
                                <ul className="p-1.5">
                                    {listing.folders.map((item) => (
                                        <li key={item.path}>
                                            <Row
                                                icon="folder"
                                                name={item.name}
                                                href={bucketURL(storageKey.id, bucket, item.path)}
                                                onDelete={() =>
                                                    setDeleting({
                                                        kind: 'folder',
                                                        name: item.name,
                                                        href: itemURL(storageKey.id, bucket, 'folders', item.path),
                                                    })
                                                }
                                            />
                                        </li>
                                    ))}
                                    {listing.files.map((file) => (
                                        <li key={file.path}>
                                            <Row
                                                icon="file"
                                                name={file.name}
                                                href={itemURL(storageKey.id, bucket, 'files', file.path)}
                                                opensElsewhere
                                                details={
                                                    <>
                                                        <span className="tabular-nums">{formatSize(file.size)}</span>
                                                        <span className="max-sm:hidden">
                                                            {formatModified(file.last_modified)}
                                                        </span>
                                                    </>
                                                }
                                                onDelete={() =>
                                                    setDeleting({
                                                        kind: 'file',
                                                        name: file.name,
                                                        href: itemURL(storageKey.id, bucket, 'files', file.path),
                                                    })
                                                }
                                            />
                                        </li>
                                    ))}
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
                            </BlockStack>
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

interface RowProps {
    icon: IconType;
    name: string;
    href: string;
    /** Files open straight from the storage, in a tab of their own. */
    opensElsewhere?: boolean;
    details?: ReactNode;
    onDelete: () => void;
}

function Row({ icon, name, href, opensElsewhere = false, details, onDelete }: RowProps) {
    return (
        <div className="flex items-center gap-1">
            <div className="min-w-0 flex-1">
                <Clickable
                    href={href}
                    target={opensElsewhere ? '_blank' : undefined}
                    borderRadius="base"
                    inlineSize="fill"
                >
                    <div className="flex items-center gap-3 p-2.5 text-[13px] leading-5">
                        <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-neutral-200 bg-white">
                            <Icon source={icon} color="subdued" />
                        </span>
                        <span className="min-w-0 flex-1 truncate font-medium text-neutral-950">{name}</span>
                        {details && <span className="flex shrink-0 gap-4 text-neutral-500">{details}</span>}
                    </div>
                </Clickable>
            </div>
            <Button
                variant="tertiary"
                tone="critical"
                icon="delete"
                accessibilityLabel={`Delete ${name}`}
                onClick={onDelete}
            />
        </div>
    );
}
