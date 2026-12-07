import { router } from '@inertiajs/react';
import { Segment } from '@xco-agency/corex-ui';

import { bucketURL, metricsURL } from '@/lib/buckets';

type Tab = 'files' | 'metrics';

const tabs: { value: Tab; label: string }[] = [
    { value: 'files', label: 'Files' },
    { value: 'metrics', label: 'Metrics' },
];

/** Goes between the files of a bucket and what Cloudflare recorded about it. */
export function BucketTabs({ storage, bucket, current }: { storage: string; bucket: string; current: Tab }) {
    function show(tab: Tab) {
        router.visit(tab === 'files' ? bucketURL(storage, bucket) : metricsURL(storage, bucket));
    }

    return (
        <div className="max-w-56">
            <Segment options={tabs} value={current} onChange={show} accessibilityLabel="View" inlineSize="fill" />
        </div>
    );
}
