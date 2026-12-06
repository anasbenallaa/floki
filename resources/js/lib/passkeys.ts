import { browserSupportsWebAuthn, WebAuthnError } from '@simplewebauthn/browser';
import { useSyncExternalStore } from 'react';

const neverChanges = () => () => {};

export function usePasskeySupport() {
    return useSyncExternalStore(neverChanges, browserSupportsWebAuthn, () => false);
}

export function passkeyErrorMessage(error: unknown) {
    const name = errorName(error);

    if (
        (error instanceof WebAuthnError && error.code === 'ERROR_AUTHENTICATOR_PREVIOUSLY_REGISTERED') ||
        name === 'InvalidStateError'
    ) {
        return "This device already has a passkey for this account. Delete the old Floki passkey from macOS Passwords or your browser's password manager, then try again.";
    }
    if (error instanceof WebAuthnError && error.code === 'ERROR_INVALID_DOMAIN') {
        return `Passkeys can't be used on ${location.hostname}. For local development, use localhost.`;
    }
    if (error instanceof WebAuthnError && error.code === 'ERROR_INVALID_RP_ID') {
        return `Passkeys can't be used on ${location.hostname}, because this app belongs to another address.`;
    }
    if (name === 'NotAllowedError') {
        return 'The passkey request was cancelled or timed out. Please try again.';
    }

    console.error(error);

    return "That didn't work. Please try again in a moment.";
}

function errorName(error: unknown): string | undefined {
    if (!(error instanceof Error)) return undefined;
    if (error.name && error.name !== 'Error' && error.name !== 'WebAuthnError') {
        return error.name;
    }
    if (error.cause instanceof Error) {
        return errorName(error.cause);
    }

    return error.name;
}
