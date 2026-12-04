import { useForm } from '@inertiajs/react';

import { ClientFields } from '@/components/clients/client-fields';
import { EditForm } from '@/components/edit-form';
import { Page } from '@/components/page';
import { type ClientData, clientData, type ClientRegion } from '@/lib/clients';

export default function CreateClient({ regions }: { regions: ClientRegion[] }) {
    const form = useForm<ClientData>(clientData(regions));

    return (
        <Page heading="New client" inlineSize="small">
            <EditForm form={form} onSave={() => form.post('/clients')}>
                <ClientFields form={form} regions={regions} />
            </EditForm>
        </Page>
    );
}
