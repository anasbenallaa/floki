import { browserSupportsWebAuthn, WebAuthnError } from '@simplewebauthn/browser';
import { useSyncExternalStore } from 'react';

const neverChanges = () => () => {};

export function usePasskeySupport() {
    return useSyncExternalStore(neverChanges, browserSupportsWebAuthn, () => false);
}

export function passkeyErrorMessage(error: unknown) {
    if (error instanceof WebAuthnError && error.code === 'ERROR_AUTHENTICATOR_PREVIOUSLY_REGISTERED') {
        return 'This device or password manager already has a passkey for your account.';
    }
    if (error instanceof Error && error.name === 'NotAllowedError') {
        return 'The passkey request was cancelled or timed out. Please try again.';
    }

    return "That didn't work. Please try again in a moment.";
}
