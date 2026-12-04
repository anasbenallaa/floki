import { Badge } from '@xco-agency/corex-ui';
import type { ComponentProps } from 'react';

import { type Status, statusLabels } from '@/lib/uptime';

const tones: Record<Status, ComponentProps<typeof Badge>['tone']> = {
    up: 'success',
    down: 'critical',
    pending: 'warning',
    maintenance: 'info',
};

export function StatusBadge({ status }: { status: Status }) {
    return <Badge tone={tones[status]}>{statusLabels[status]}</Badge>;
}
