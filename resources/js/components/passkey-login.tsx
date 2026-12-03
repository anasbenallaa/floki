import { router, useHttp } from '@inertiajs/react';
import {
    browserSupportsWebAuthnAutofill,
    type PublicKeyCredentialRequestOptionsJSON,
    startAuthentication,
    WebAuthnAbortService,
} from '@simplewebauthn/browser';
import { Banner, Button } from '@xco-agency/corex-ui';
import { useEffect, useEffectEvent, useRef, useState } from 'react';

import { passkeyErrorMessage, usePasskeySupport } from '@/lib/passkeys';

export function PasskeyLogin({ remember }: { remember: boolean }) {
    const supported = usePasskeySupport();
    const http = useHttp<Record<string, never>, PublicKeyCredentialRequestOptionsJSON>({});
    const [processing, setProcessing] = useState(false);
    const [error, setError] = useState<string>();

    // The browser may offer a passkey long after the page opens, so read the checkbox at that point...
    const latestRemember = useRef(remember);
    useEffect(() => {
        latestRemember.current = remember;
    }, [remember]);

    async function askForPasskey(useBrowserAutofill: boolean) {
        const passkey = await startAuthentication({
            optionsJSON: await http.post('/login/passkey/options'),
            useBrowserAutofill,
            // The email input is inside a web component, where this check can't see it...
            verifyBrowserAutofillInput: false,
        });

        setProcessing(true);
        router.post(
            '/login/passkey',
            { passkey: JSON.stringify(passkey), remember: latestRemember.current },
            {
                onError: (errors) => {
                    setError(errors.passkey);
                    void offerInAutofill();
                },
                onFinish: () => setProcessing(false),
            },
        );
    }

    async function offerInAutofill() {
        if (!(await browserSupportsWebAuthnAutofill())) return;

        // Autofill is a bonus that nobody asked for, so it fails quietly...
        await askForPasskey(true).catch(() => {});
    }

    async function logIn() {
        setError(undefined);
        setProcessing(true);

        try {
            await askForPasskey(false);
        } catch (error) {
            setProcessing(false);
            setError(passkeyErrorMessage(error));
            void offerInAutofill();
        }
    }

    const offerOnOpen = useEffectEvent(offerInAutofill);
    useEffect(() => {
        void offerOnOpen();

        return () => WebAuthnAbortService.cancelCeremony();
    }, []);

    if (!supported) return null;

    return (
        <>
            {error && <Banner tone="critical">{error}</Banner>}
            <Button icon="passkey" inlineSize="fill" loading={processing} onClick={logIn}>
                Log in with a passkey
            </Button>
        </>
    );
}
