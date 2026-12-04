import { router, useHttp } from '@inertiajs/react';
import { type PublicKeyCredentialRequestOptionsJSON, startAuthentication } from '@simplewebauthn/browser';
import { Button } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { passkeyErrorMessage, usePasskeySupport } from '@/lib/passkeys';

export function PasskeyUnlock({ onError }: { onError: (message?: string) => void }) {
    const supported = usePasskeySupport();
    const http = useHttp<Record<string, never>, PublicKeyCredentialRequestOptionsJSON>({});
    const [processing, setProcessing] = useState(false);

    async function unlock() {
        onError(undefined);
        setProcessing(true);

        try {
            const passkey = await startAuthentication({
                optionsJSON: await http.post('/vault/unlock/passkey/options'),
            });

            router.post(
                '/vault/unlock/passkey',
                { passkey: JSON.stringify(passkey) },
                {
                    onError: (errors) => onError(errors.passkey),
                    onFinish: () => setProcessing(false),
                },
            );
        } catch (error) {
            setProcessing(false);
            onError(passkeyErrorMessage(error));
        }
    }

    if (!supported) return null;

    return (
        <Button icon="passkey" loading={processing} onClick={unlock}>
            Unlock with a passkey
        </Button>
    );
}
