export type ClientType = 'individual' | 'company';

export type ClientStatus = (typeof clientStatuses)[number]['value'];

export interface Client {
    id: number;
    type: ClientType;
    status: ClientStatus;
    name: string;
    country: string;
    /** The ones that are filled in. */
    identifiers: Record<string, string>;
    email: string | null;
    phone: string | null;
    address: string | null;
    city: string | null;
    state: string | null;
    zip_code: string | null;
    created_at: string;
}

/** A number that some clients have, like the one of their identity card. */
export interface ClientIdentifier {
    key: string;
    label: string;
    example: string;
    /** The one that clients like this have to give, like the SIREN of a company in France. */
    required: boolean;
}

/** Countries whose clients have the same identifiers. The last region is for every other country. */
export type ClientRegion = { countries: string[] } & Record<ClientType, ClientIdentifier[]>;

export const clientTypes = [
    { value: 'individual', label: 'Individual', icon: 'person' },
    { value: 'company', label: 'Company', icon: 'store' },
] as const;

export const clientStatuses = [
    { value: 'active', label: 'Active', tone: 'success' },
    { value: 'flagged', label: 'Red flag', tone: 'critical' },
    { value: 'inactive', label: 'Inactive', tone: 'warning' },
    { value: 'archived', label: 'Archived', tone: 'neutral' },
] as const;

export type ClientData = ReturnType<typeof clientData>;

/** What a form starts with, where a new client is an active one and a person in Morocco. */
export function clientData(regions: ClientRegion[], client?: Client) {
    const identifiers = regions.flatMap(({ individual, company }) => [...individual, ...company]);

    return {
        type: client?.type ?? 'individual',
        status: client?.status ?? 'active',
        name: client?.name ?? '',
        country: client?.country ?? 'MA',
        identifiers: Object.fromEntries(identifiers.map(({ key }) => [key, client?.identifiers[key] ?? ''])),
        email: client?.email ?? '',
        phone: client?.phone ?? '',
        address: client?.address ?? '',
        city: client?.city ?? '',
        state: client?.state ?? '',
        zip_code: client?.zip_code ?? '',
    };
}

export function identifiersOf({ type, country }: ClientData, regions: ClientRegion[]) {
    const region = regions.find(({ countries }) => countries.includes(country)) ?? regions[regions.length - 1];

    return region[type];
}
