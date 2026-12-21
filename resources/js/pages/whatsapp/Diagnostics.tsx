import { Badge, Banner, BlockStack, Card, Text } from '@xco-agency/corex-ui';

import { Page } from '@/components/page';
import { NumberStatusBadge } from '@/components/whatsapp/number-status';
import { chatTime, type NumberStatus } from '@/lib/whatsapp';

interface Check {
    name: string;
    status: 'ok' | 'warning' | 'failed';
    detail: string;
    fix?: string;
}

interface Line {
    name: string;
    session_id: string;
    status: NumberStatus;
    engine_status: string;
    last_seen_at: string | null;
}

interface Props {
    checks: Check[];
    numbers: Line[];
    ranAt: string;
    config: { minIntervalSeconds: number };
}

const tones = { ok: 'success', warning: 'warning', failed: 'critical' } as const;
const labels = { ok: 'OK', warning: 'Check', failed: 'Failing' } as const;

export default function Diagnostics({ checks, numbers, ranAt, config }: Props) {
    const failing = checks.filter((check) => check.status === 'failed');

    return (
        <Page
            heading="WhatsApp diagnostics"
            backTo={{ label: 'Numbers', href: '/whatsapp/clients' }}
            inlineSize="small"
            primaryAction={{ label: 'Check again', icon: 'refresh', href: '/whatsapp/diagnostics' }}
        >
            <BlockStack gap="base">
                {failing.length > 0 ? (
                    <Banner
                        tone="critical"
                        heading={`${failing.length} check${failing.length === 1 ? '' : 's'} failing`}
                    >
                        Start with the first one that fails: the ones after it often fail because of it.
                    </Banner>
                ) : (
                    <Banner tone="success">Embedded WhatsApp engine is healthy.</Banner>
                )}
                {checks.map((check) => (
                    <Card
                        key={check.name}
                        heading={check.name}
                        actions={<Badge tone={tones[check.status]}>{labels[check.status]}</Badge>}
                    >
                        <BlockStack gap="small">
                            <Text>{check.detail}</Text>
                            {check.fix && <Text color="subdued">{check.fix}</Text>}
                        </BlockStack>
                    </Card>
                ))}
                {numbers.length > 0 && (
                    <Card heading="Numbers">
                        <ul className="divide-y divide-neutral-100 text-[13px]">
                            {numbers.map((number) => (
                                <li
                                    key={number.session_id}
                                    className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2"
                                >
                                    <span className="font-medium text-neutral-950">{number.name}</span>
                                    <code className="rounded bg-neutral-100 px-1 py-0.5 text-[12px]">
                                        {number.session_id}
                                    </code>
                                    <NumberStatusBadge status={number.status} />
                                    <span className="text-neutral-500">Engine: {number.engine_status}</span>
                                    <span className="text-neutral-500">
                                        {number.last_seen_at
                                            ? `last seen ${chatTime(number.last_seen_at)}`
                                            : 'never connected'}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </Card>
                )}
                <Card heading="Deployment notes">
                    <BlockStack gap="small">
                        <Text color="subdued">
                            WhatsApp runs directly inside Floki with Postgres device storage and outbound pacing every{' '}
                            {config.minIntervalSeconds}s per number. Run only one Floki replica per database so WhatsApp
                            never kicks off duplicate connections.
                        </Text>
                        <Text color="subdued">Checked {chatTime(ranAt)}.</Text>
                    </BlockStack>
                </Card>
            </BlockStack>
        </Page>
    );
}
