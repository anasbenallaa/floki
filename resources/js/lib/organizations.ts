import type { OrganizationType } from '@/lib/invoices/invoice';

const labels: Record<OrganizationType, string> = { 'self-employed': 'Self-employed', llc: 'LLC' };

/** Where a page shows each of the organizations in a year. */
export const organizationViews = (page: string, year: number) =>
    Object.entries(labels).map(([organization, label]) => ({ label, href: `${page}/${organization}/${year}` }));
