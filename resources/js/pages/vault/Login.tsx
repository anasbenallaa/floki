import { useForm } from '@inertiajs/react';
import { Card } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { DeleteLogin } from '@/components/delete-login';
import { EditForm } from '@/components/edit-form';
import { type LoginData, LoginFields } from '@/components/login-fields';
import { Page } from '@/components/page';

interface OpenedLogin {
    id: number;
    websites: string[];
    username: string | null;
    password: string;
    notes: string | null;
}

export default function Login({ login }: { login: OpenedLogin }) {
    const [deleting, setDeleting] = useState(false);
    const form = useForm<LoginData>({
        websites: login.websites,
        username: login.username ?? '',
        password: login.password,
        notes: login.notes ?? '',
    });

    function save() {
        form.patch(`/vault/logins/${login.id}`, {
            preserveScroll: true,
            // The websites may come back shorter than they were entered...
            onSuccess: ({ props }) => {
                if (props.login) form.setData('websites', (props.login as OpenedLogin).websites);
            },
        });
    }

    return (
        <Page
            heading={login.websites[0]}
            inlineSize="small"
            secondaryActions={[{ label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) }]}
        >
            <Card heading="Login">
                <EditForm form={form} onSave={save}>
                    <LoginFields form={form} saved />
                </EditForm>
            </Card>
            <DeleteLogin login={login} open={deleting} onClose={() => setDeleting(false)} />
        </Page>
    );
}
