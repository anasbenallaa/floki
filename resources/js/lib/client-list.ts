import type { Client, ClientType } from '@/lib/clients';
import { countryName } from '@/lib/countries';
import { type Comparisons, type ListColumn, type ListView, passes } from '@/lib/lists';
import { hasWords } from '@/lib/search';

/** Which clients the list shows. */
export type ClientView = ListView<ClientType | 'all', 'status' | 'country'>;

export type ClientColumn = 'client' | 'status' | 'type' | 'country' | 'email' | 'phone' | 'city' | 'added';

export const clientColumns: ListColumn<ClientColumn>[] = [
    {
        key: 'client',
        label: 'Client',
        visible: true,
        minWidth: 240,
        hideable: false,
        reorderable: false,
        sort: 'ascending',
    },
    { key: 'status', label: 'Status', visible: true, minWidth: 110 },
    { key: 'type', label: 'Type', visible: true, minWidth: 110 },
    { key: 'country', label: 'Country', visible: true, minWidth: 130, sort: 'ascending' },
    { key: 'email', label: 'Email', visible: true, minWidth: 200 },
    { key: 'phone', label: 'Phone', visible: false, minWidth: 150 },
    { key: 'city', label: 'City', visible: false, minWidth: 130 },
    { key: 'added', label: 'Added', visible: false, minWidth: 120, sort: 'descending' },
];

export const compareClients: Comparisons<ClientColumn, Client> = {
    client: (a, b) => a.name.localeCompare(b.name, 'en'),
    country: (a, b) => countryName(a.country).localeCompare(countryName(b.country), 'en'),
    added: (a, b) => a.id - b.id,
};

export function findClients(clients: Client[], { tab, search, filters }: ClientView, hidesArchived: boolean) {
    // Whoever filters by status decides about archived clients with it...
    const withArchived = !hidesArchived || filters.some(({ key, values }) => key === 'status' && values.length > 0);

    return clients.filter(
        (client) =>
            (tab === 'all' || client.type === tab) &&
            (withArchived || client.status !== 'archived') &&
            passes(filters, client) &&
            hasWords(search, [
                client.name,
                client.email,
                client.phone,
                client.city,
                countryName(client.country),
                ...Object.values(client.identifiers),
            ]),
    );
}
