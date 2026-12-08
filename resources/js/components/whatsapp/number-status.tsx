import { Badge } from '@xco-agency/corex-ui';

import { type NumberStatus, statusLabels, statusTones } from '@/lib/whatsapp';

export function NumberStatusBadge({ status }: { status: NumberStatus }) {
    return <Badge tone={statusTones[status]}>{statusLabels[status]}</Badge>;
}
