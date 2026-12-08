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
    floki_status: NumberStatus;
    wasla_status: string;
    last_event_at: string | null;
}

interface Props {
    checks: Check[];
    numbers: Line[];
    ranAt: string;
    setup: { waslaUrl: string; hostname: string; webhookUrl: string };
}

const tones = { ok: 'success', warning: 'warning', failed: 'critical' } as const;
const labels = { ok: 'OK', warning: 'Check', failed: 'Failing' } as const;

export default function Diagnostics({ checks, numbers, ranAt, setup }: Props) {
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
                    <Banner tone="success">Floki and Wasla can reach each other.</Banner>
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
                                    <NumberStatusBadge status={number.floki_status} />
                                    <span className="text-neutral-500">
                                        Wasla: {number.wasla_status || 'not asked'}
                                    </span>
                                    <span className="text-neutral-500">
                                        {number.last_event_at
                                            ? `last event ${chatTime(number.last_event_at)}`
                                            : 'no event received'}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </Card>
                )}
                <Card heading="What Wasla needs from Floki">
                    <BlockStack gap="small">
                        <Text color="subdued">
                            In Wasla: <code>FLOKI_WEBHOOK_URL</code> is where Wasla posts events, and must name a host
                            that Wasla's container reaches on the shared Docker network. This container is{' '}
                            <code>{setup.hostname}</code>, so <code>{setup.webhookUrl}</code> works when both are on the
                            same network (use Floki's service name instead if Coolify gives it one).
                        </Text>
                        <Text color="subdued">
                            In Floki: <code>WASLA_URL</code> is <code>{setup.waslaUrl || 'not set'}</code>, and
                            <code> WASLA_SECRET</code> must be the same value in both.
                        </Text>
                        <Text color="subdued">Checked at {new Date(ranAt).toLocaleTimeString()}.</Text>
                    </BlockStack>
                </Card>
            </BlockStack>
        </Page>
    );
}
