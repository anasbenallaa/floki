import { usePage } from '@inertiajs/react';
import { useState } from 'react';

import { SecondSidebar, SidebarHeading } from '@/components/second-sidebar';
import { SidebarLink } from '@/components/sidebar-link';
import { bucketURL, type KeyBuckets } from '@/lib/buckets';

/** The buckets of every storage key, grouped by key. */
export function BucketsSidebar({ open }: { open: boolean }) {
    const { url, props } = usePage<{ buckets?: KeyBuckets[] }>();
    const [groups, setGroups] = useState<KeyBuckets[]>([]);
    const path = url.split('?')[0];

    // The links stay while the buckets load again, and while the sidebar closes...
    if (props.buckets && props.buckets !== groups) setGroups(props.buckets);

    return (
        <SecondSidebar open={open} heading="Buckets">
            <div className="min-h-0 flex-1 overflow-y-auto px-3.5 pb-4.75">
                {groups.map((group) => (
                    <section key={group.key} aria-label={group.name} className="group/section">
                        <SidebarHeading>{group.name}</SidebarHeading>
                        {group.problem && (
                            <p className="px-1.5 pb-1 text-[12px] leading-4 text-[#8a8a8a]">{group.problem}</p>
                        )}
                        {group.buckets.map((bucket) => {
                            const href = bucketURL(group.key, bucket);

                            return (
                                <div key={bucket} className="pb-px">
                                    <SidebarLink label={bucket} href={href} icon="database" active={path === href} />
                                </div>
                            );
                        })}
                    </section>
                ))}
            </div>
        </SecondSidebar>
    );
}
