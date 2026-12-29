import { router } from '@inertiajs/react';
import { type PublicKeyCredentialRequestOptionsJSON, startAuthentication } from '@simplewebauthn/browser';
import { Button } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

import { type Pairing, type Proposal, type UnlockPrompt } from '@/lib/assistant';
import { passkeyErrorMessage, usePasskeySupport } from '@/lib/passkeys';

function xsrfToken() {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

    return match ? decodeURIComponent(match[1]) : '';
}

async function post(path: string, body: unknown) {
    return fetch(path, {
        method: 'POST',
        credentials: 'same-origin',
        headers: {
            'Content-Type': 'application/json',
            Accept: 'application/json',
            'X-Requested-With': 'XMLHttpRequest',
            'X-XSRF-TOKEN': xsrfToken(),
        },
        body: JSON.stringify(body),
    });
}

/** Asks for the account password or a passkey, as the vault page does, before the buckets can be read. */
export function UnlockCard({ prompt, onUnlocked }: { prompt: UnlockPrompt; onUnlocked: () => void }) {
    const [password, setPassword] = useState('');
    const [error, setError] = useState<string>();
    const [busy, setBusy] = useState(false);
    const [done, setDone] = useState(false);
    const passkeys = usePasskeySupport();

    async function unlockWithPassword() {
        if (!password || busy) return;
        setBusy(true);
        setError(undefined);
        try {
            const response = await post('/vault/unlock', { password });
            if (response.ok) {
                setDone(true);
                onUnlocked();
            } else {
                setError("That password isn't right.");
            }
        } catch {
            setError("The vault couldn't be unlocked. Try again.");
        } finally {
            setPassword('');
            setBusy(false);
        }
    }

    async function unlockWithPasskey() {
        setBusy(true);
        setError(undefined);
        try {
            const options = await post('/vault/unlock/passkey/options', {});
            const passkey = await startAuthentication({
                optionsJSON: (await options.json()) as PublicKeyCredentialRequestOptionsJSON,
            });
            const response = await post('/vault/unlock/passkey', { passkey: JSON.stringify(passkey) });
            if (response.ok) {
                setDone(true);
                onUnlocked();
            } else {
                setError("That passkey couldn't unlock the vault.");
            }
        } catch (failure) {
            setError(passkeyErrorMessage(failure));
        } finally {
            setBusy(false);
        }
    }

    if (done) {
        return (
            <p className="assistant-message shrink-0 rounded-xl bg-emerald-50 p-3 text-emerald-800">
                Unlocked. Ask again to see the buckets.
            </p>
        );
    }

    return (
        <form
            className="assistant-message shrink-0 rounded-xl border border-neutral-200 p-3"
            onSubmit={(event) => {
                event.preventDefault();
                void unlockWithPassword();
            }}
        >
            <p className="font-medium text-black">Unlock the buckets</p>
            <p className="mt-1 text-neutral-500">
                {prompt.has_passkey ? 'Use a passkey or your account password' : 'Enter your account password'} to see
                the buckets. They lock again after 15 minutes.
            </p>
            <input
                type="password"
                value={password}
                autoComplete="current-password"
                aria-label="Account password"
                placeholder="Account password"
                onChange={(event) => setPassword(event.target.value)}
                className="focus-ring mt-2 block w-full rounded-lg border border-neutral-200 px-3 py-1.5"
            />
            {error && (
                <p role="alert" className="mt-2 text-red-700">
                    {error}
                </p>
            )}
            <div className="mt-3 flex justify-end gap-2">
                {prompt.has_passkey && passkeys && (
                    <Button disabled={busy} onClick={() => void unlockWithPasskey()}>
                        Use a passkey
                    </Button>
                )}
                <Button variant="primary" type="submit" loading={busy} disabled={!password}>
                    Unlock
                </Button>
            </div>
        </form>
    );
}

/** The QR code of a WhatsApp number, refreshed until the phone scans it. */
export function PairingCard({ pairing }: { pairing: Pairing }) {
    const [current, setCurrent] = useState(pairing);

    useEffect(() => setCurrent(pairing), [pairing]);

    useEffect(() => {
        if (current.status === 'connected') return;
        const timer = setInterval(() => {
            fetch(`/assistant/whatsapp/${current.id}`, {
                credentials: 'same-origin',
                headers: { Accept: 'application/json', 'X-Requested-With': 'XMLHttpRequest' },
            })
                .then((response) => (response.ok ? (response.json() as Promise<Pairing>) : undefined))
                .then((next) => next && setCurrent(next))
                .catch(() => undefined);
        }, 4000);

        return () => clearInterval(timer);
    }, [current.id, current.status]);

    const connected = current.status === 'connected';

    return (
        <div className="assistant-message shrink-0 rounded-xl border border-neutral-200 p-3">
            <p className={`font-medium ${connected ? 'text-emerald-700' : 'text-black'}`}>
                {connected ? `${current.name} is connected` : `Scan to connect ${current.name}`}
            </p>
            {!connected && current.qr_image && (
                <img
                    src={current.qr_image}
                    alt={`QR code to link ${current.name}`}
                    className="mt-2 size-48 rounded-lg bg-white"
                />
            )}
            {!connected && !current.qr_image && current.pair_code && (
                <p className="mt-2 font-mono text-lg">{current.pair_code}</p>
            )}
            <p className="mt-2 text-neutral-500">
                {connected
                    ? 'The number is linked to WhatsApp.'
                    : 'On the phone: WhatsApp, then Linked devices, then Link a device. The code refreshes by itself.'}
            </p>
            <p className="text-neutral-500">Status: {current.status}</p>
        </div>
    );
}

/** The QR code that a confirmed WhatsApp card answered with, if it did. */
export function pairingOf(proposal: Proposal): Pairing | undefined {
    if (proposal.status !== 'saved' || !proposal.result) return undefined;
    const result = proposal.result as { added?: Pairing; number?: Pairing };
    const pairing = result.added ?? result.number;

    return pairing && typeof pairing.id === 'number' ? pairing : undefined;
}

export function reloadPage() {
    router.reload();
}
