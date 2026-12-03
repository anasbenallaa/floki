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
    if (error instanceof WebAuthnError && error.code === 'ERROR_INVALID_DOMAIN') {
        return `Passkeys can't be used on ${location.hostname}. For local development, use localhost.`;
    }
    if (error instanceof WebAuthnError && error.code === 'ERROR_INVALID_RP_ID') {
        return `Passkeys can't be used on ${location.hostname}, because this app belongs to another address.`;
    }
    if (error instanceof Error && error.name === 'NotAllowedError') {
        return 'The passkey request was cancelled or timed out. Please try again.';
    }

    console.error(error);

    return "That didn't work. Please try again in a moment.";
}
