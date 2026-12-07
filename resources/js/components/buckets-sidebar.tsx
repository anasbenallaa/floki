import { usePage } from '@inertiajs/react';
import { Fragment, useState } from 'react';

import { SecondSidebar, SidebarHeading } from '@/components/second-sidebar';
import { SidebarLink } from '@/components/sidebar-link';
import { bucketURL, type StorageBuckets } from '@/lib/buckets';

interface Section {
    /** The tag of the storage in the section, or nothing for the storage without one. */
    tag: string | null;
    keys: StorageBuckets[];
}

/** Puts the keys without a tag first, then the keys of each tag, by name. */
function byTag(keys: StorageBuckets[]) {
    const sections = new Map<string | null, Section>([[null, { tag: null, keys: [] }]]);
    for (const key of keys) {
        const section = sections.get(key.tag) ?? { tag: key.tag, keys: [] };
        section.keys.push(key);
        sections.set(key.tag, section);
    }

    return [...sections.values()]
        .filter((section) => section.keys.length > 0)
        .sort((a, b) => (a.tag === null ? -1 : b.tag === null ? 1 : a.tag.localeCompare(b.tag)));
}

/** The buckets of every storage key and Cloudflare token, grouped by their tags. */
export function BucketsSidebar({ open }: { open: boolean }) {
    const { url, props } = usePage<{ buckets?: StorageBuckets[] }>();
    const [keys, setKeys] = useState<StorageBuckets[]>([]);
    const path = url.split('?')[0];

    // The links stay while the buckets load again, and while the sidebar closes...
    if (props.buckets && props.buckets !== keys) setKeys(props.buckets);

    return (
        <SecondSidebar open={open} heading="Buckets">
            <div className="min-h-0 flex-1 overflow-y-auto px-3.5 pb-4.75">
                {byTag(keys).map((section) => (
                    <section
                        key={section.tag ?? ''}
                        aria-label={section.tag ?? undefined}
                        className={`group/section ${section.tag === null ? 'pt-1.5' : ''}`}
                    >
                        {section.tag !== null && <SidebarHeading>{section.tag}</SidebarHeading>}
                        {section.keys.map((key) => (
                            <Fragment key={key.ref || key.name}>
                                {key.problem && (
                                    <p className="px-1.5 pb-1 text-[12px] leading-4 text-[#8a8a8a]">
                                        {key.name}: {key.problem}
                                    </p>
                                )}
                                {key.buckets.map((bucket) => {
                                    const href = bucketURL(key.ref, bucket);

                                    return (
                                        <div key={bucket} className="pb-px">
                                            <SidebarLink
                                                label={bucket}
                                                href={href}
                                                icon="database"
                                                active={path === href || path === `${href}/metrics`}
                                            />
                                        </div>
                                    );
                                })}
                            </Fragment>
                        ))}
                    </section>
                ))}
            </div>
        </SecondSidebar>
    );
}
