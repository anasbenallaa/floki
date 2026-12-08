import { Link } from '@inertiajs/react';
import { Icon } from '@xco-agency/corex-ui';

import { bucketURL, crumbs, folderVisit, type MetricsPeriod } from '@/lib/buckets';

/** The bucket and the folders that lead to the open one, after the heading. */
export function Breadcrumbs({
    storage,
    bucket,
    folder,
    period,
}: {
    storage: string;
    bucket: string;
    folder: string;
    period?: MetricsPeriod;
}) {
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
                                    href={bucketURL(storage, bucket, crumb.path, period)}
                                    {...folderVisit}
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
