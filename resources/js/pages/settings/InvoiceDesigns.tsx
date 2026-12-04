import { Link } from '@inertiajs/react';
import { Badge, Card, EmptyState } from '@xco-agency/corex-ui';

import { DesignPreview } from '@/components/invoices/design-preview';
import { Page } from '@/components/page';
import { completeLayout } from '@/lib/invoices/layout';
import type { InvoiceDesign, InvoiceOrganization } from '@/lib/invoices/variables';

export default function InvoiceDesigns({ organizations }: { organizations: InvoiceOrganization[] }) {
    const cards = organizations.flatMap((organization) =>
        organization.designs.map((design) => (
            <li key={design.id}>
                <DesignCard design={design} organization={organization} />
            </li>
        )),
    );

    return (
        <Page heading="Invoice designs" primaryAction={{ label: 'Create design', href: '/settings/invoices/create' }}>
            {cards.length === 0 ? (
                <Card>
                    <EmptyState heading="No designs yet">
                        Pick a template, and make it yours with blocks, colors and the details of your organization.
                    </EmptyState>
                </Card>
            ) : (
                <ul className="grid grid-cols-2 gap-x-4 gap-y-6 md:grid-cols-3 xl:grid-cols-4">{cards}</ul>
            )}
        </Page>
    );
}

function DesignCard({ design, organization }: { design: InvoiceDesign; organization: InvoiceOrganization }) {
    return (
        <Link
            href={`/settings/invoices/${design.id}`}
            className="focus-ring group/design block rounded-xl text-[13px] leading-5"
        >
            <span className="block overflow-hidden rounded-xl bg-neutral-100 px-4 pt-4 ring-1 ring-neutral-200 transition-colors group-hover/design:bg-neutral-200">
                <span className="block overflow-hidden rounded-t-sm shadow-md">
                    <DesignPreview layout={completeLayout(design.layout)} organization={organization} />
                </span>
            </span>
            <span className="mt-2 flex h-6 items-center gap-2 px-1">
                <span className="truncate font-medium text-neutral-950">{design.name}</span>
                {design.is_default && <Badge tone="success">Default</Badge>}
            </span>
            <span className="block truncate px-1 text-neutral-500">{organization.label}</span>
        </Link>
    );
}
