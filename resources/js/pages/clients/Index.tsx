import { Avatar, Card, EmptyState, Link, SearchField, Segment, Table } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { Page } from '@/components/page';
import { type Client, type ClientType, clientTypes } from '@/lib/clients';
import { countryName } from '@/lib/countries';
import { initials } from '@/lib/initials';
import { hasWords } from '@/lib/search';

const filters = [
    { value: 'all', label: 'All' },
    { value: 'individual', label: 'Individuals' },
    { value: 'company', label: 'Companies' },
] satisfies { value: ClientType | 'all'; label: string }[];

const typeLabels = Object.fromEntries(clientTypes.map(({ value, label }) => [value, label]));

export default function Clients({ clients }: { clients: Client[] }) {
    const [type, setType] = useState<ClientType | 'all'>('all');
    const [search, setSearch] = useState('');
    const found = clients.filter(
        (client) =>
            (type === 'all' || client.type === type) &&
            hasWords(search, [
                client.name,
                client.email,
                client.phone,
                client.city,
                countryName(client.country),
                ...Object.values(client.identifiers),
            ]),
    );

    return (
        <Page heading="Clients" primaryAction={{ label: 'New client', href: '/clients/create' }}>
            <Card padding={clients.length === 0 ? undefined : 'none'}>
                {clients.length === 0 ? (
                    <EmptyState heading="No clients yet">
                        Add the people and companies you work for, with the details that their invoices need.
                    </EmptyState>
                ) : (
                    <>
                        <div className="flex items-center gap-3 px-3 pt-3 max-sm:flex-col max-sm:items-stretch">
                            <Segment
                                accessibilityLabel="Client type"
                                options={filters}
                                value={type}
                                onChange={setType}
                            />
                            <div className="flex-1">
                                <SearchField
                                    label="Search clients"
                                    labelAccessibilityVisibility="exclusive"
                                    placeholder="Search clients"
                                    value={search}
                                    onChange={setSearch}
                                />
                            </div>
                        </div>
                        {found.length === 0 ? (
                            <EmptyState heading="No clients found">Try another name, city or number.</EmptyState>
                        ) : (
                            <ClientTable clients={found} />
                        )}
                    </>
                )}
            </Card>
        </Page>
    );
}

function ClientTable({ clients }: { clients: Client[] }) {
    return (
        <Table>
            <Table.HeaderRow>
                <Table.HeaderCell listSlot="primary">Client</Table.HeaderCell>
                <Table.HeaderCell listSlot="inline">Type</Table.HeaderCell>
                <Table.HeaderCell listSlot="inline">Country</Table.HeaderCell>
                <Table.HeaderCell listSlot="secondary">Email</Table.HeaderCell>
            </Table.HeaderRow>
            <Table.Body>
                {clients.map(({ id, type, name, country, email }) => (
                    <Table.Row key={id} clickDelegate={`client-${id}`}>
                        <Table.Cell>
                            <div className="flex items-center gap-3">
                                <Avatar name={name} initials={initials(name)} size="small" />
                                <Link id={`client-${id}`} href={`/clients/${id}`}>
                                    <span className="font-medium text-neutral-950">{name}</span>
                                </Link>
                            </div>
                        </Table.Cell>
                        <Table.Cell>{typeLabels[type]}</Table.Cell>
                        <Table.Cell>
                            <span className="sm:hidden">· </span>
                            {countryName(country)}
                        </Table.Cell>
                        <Table.Cell>
                            <span className="max-sm:hidden">{email}</span>
                        </Table.Cell>
                    </Table.Row>
                ))}
            </Table.Body>
        </Table>
    );
}
