import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import { ClientFields } from '@/components/clients/client-fields';
import { DeleteClient } from '@/components/clients/delete-client';
import { EditForm } from '@/components/edit-form';
import { Page } from '@/components/page';
import { type Client, type ClientData, clientData, type ClientRegion } from '@/lib/clients';

export default function EditClient({ client, regions }: { client: Client; regions: ClientRegion[] }) {
    const [deleting, setDeleting] = useState(false);
    const form = useForm<ClientData>(clientData(regions, client));

    function save() {
        form.patch(`/clients/${client.id}`, {
            preserveScroll: true,
            // Numbers come back tidied up, and without the ones of another type or country...
            onSuccess: ({ props }) => {
                if (props.client) form.setData(clientData(regions, props.client as Client));
            },
        });
    }

    return (
        <Page
            heading={client.name}
            inlineSize="small"
            secondaryActions={[{ label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) }]}
        >
            <EditForm form={form} onSave={save}>
                <ClientFields form={form} regions={regions} />
            </EditForm>
            <DeleteClient client={client} open={deleting} onClose={() => setDeleting(false)} />
        </Page>
    );
}
