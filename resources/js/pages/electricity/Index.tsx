import { Badge, Card, EmptyState, Link, Table, Text } from '@xco-agency/corex-ui';

import { DownloadElectricityReceipt } from '@/components/electricity/download-receipt';
import { Page } from '@/components/page';
import { formatDate } from '@/lib/dates';
import { type ElectricityStatement, formatDH, formatKWh, formatScaled, monthLabel } from '@/lib/electricity';

interface Props {
    statements: ElectricityStatement[];
    account_name: string;
}

export default function Electricity({ statements, account_name }: Props) {
    return (
        <Page
            heading="Electricity"
            primaryAction={{ label: 'New month', href: '/electricity/create', phoneIcon: 'plus' }}
            secondaryActions={[{ label: 'Settings', href: '/settings/electricity' }]}
        >
            <Card padding={statements.length === 0 ? undefined : 'none'}>
                {statements.length === 0 ? (
                    <EmptyState heading="No receipts yet">
                        Every month, write the new index of {account_name}'s sub-meter and the household's consumption,
                        which chooses the tranche. Check the tariff in the{' '}
                        <Link href="/settings/electricity">electricity settings</Link> first.
                    </EmptyState>
                ) : (
                    <Table>
                        <Table.HeaderRow>
                            <Table.HeaderCell listSlot="primary">Month</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">ID</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Index</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Consumption</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Household</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Status</Table.HeaderCell>
                            <Table.HeaderCell listSlot="secondary" format="currency">
                                Total due
                            </Table.HeaderCell>
                            <Table.HeaderCell listSlot="inline">
                                <Text accessibilityVisibility="exclusive">Download</Text>
                            </Table.HeaderCell>
                        </Table.HeaderRow>
                        <Table.Body>
                            {statements.map((statement) => (
                                <Table.Row key={statement.id} clickDelegate={`electricity-${statement.id}`}>
                                    <Table.Cell>
                                        <Link id={`electricity-${statement.id}`} href={`/electricity/${statement.id}`}>
                                            <span className="font-medium text-neutral-950">
                                                {monthLabel(statement)}
                                            </span>
                                        </Link>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <span className="font-mono whitespace-nowrap tabular-nums">
                                            {statement.reference}
                                        </span>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <span className="whitespace-nowrap tabular-nums">
                                            {formatScaled(statement.previous_index, 3)} →{' '}
                                            {formatScaled(statement.current_index, 3)}
                                        </span>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <span className="whitespace-nowrap tabular-nums">
                                            {formatKWh(statement.current_index - statement.previous_index)}
                                        </span>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <span className="whitespace-nowrap tabular-nums">
                                            {formatKWh(statement.household)}
                                        </span>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <div className="flex flex-wrap gap-1">
                                            {statement.status === 'confirmed' && !statement.paid_on && (
                                                <Badge tone="info">Confirmed</Badge>
                                            )}
                                            {statement.status !== 'confirmed' && <Badge>Draft</Badge>}
                                            {statement.paid_on ? (
                                                <Badge tone="success">Paid {formatDate(statement.paid_on)}</Badge>
                                            ) : (
                                                <Badge tone="warning">Unpaid</Badge>
                                            )}
                                        </div>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <span className="font-semibold text-neutral-950">
                                            {formatDH(statement.total)}
                                        </span>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <DownloadElectricityReceipt statement={statement} accountName={account_name} />
                                    </Table.Cell>
                                </Table.Row>
                            ))}
                        </Table.Body>
                    </Table>
                )}
            </Card>
        </Page>
    );
}
