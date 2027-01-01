import { useForm } from '@inertiajs/react';
import { Modal } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';
import { type ServerFormData, ServerFields } from '@/components/server-fields';

interface Props {
    open: boolean;
    onClose: () => void;
    tags: string[];
}

export function AddServer({ open, onClose, tags }: Props) {
    const form = useForm<ServerFormData>({
        name: '',
        tag: '',
        host: '',
        port: '22',
        username: 'root',
        auth_type: 'password',
        password: '',
        private_key: '',
        passphrase: '',
        clear_passphrase: false,
        notes: '',
    });

    const { name, host, port, username, auth_type, password, private_key } = form.data;
    const portNum = Number.parseInt(port, 10);
    const hasSecret = auth_type === 'password' ? password !== '' : private_key.trim() !== '';
    const complete =
        name.trim() !== '' &&
        host.trim() !== '' &&
        username.trim() !== '' &&
        Number.isInteger(portNum) &&
        portNum >= 1 &&
        portNum <= 65535 &&
        hasSecret;

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (!complete) return;
        form.transform((data) => ({
            ...data,
            port: Number.parseInt(data.port, 10) || 22,
        }));
        form.post('/vault/servers', { onSuccess: close });
    }

    return (
        <Modal
            heading="New server"
            open={open}
            onClose={close}
            primaryAction={{
                content: 'Save server',
                disabled: !complete,
                loading: form.processing,
                onAction: submit,
            }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <ServerFields form={form} tags={tags} />
            </Form>
        </Modal>
    );
}
