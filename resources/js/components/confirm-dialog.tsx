import { Modal, Text } from '@xco-agency/corex-ui';
import { createContext, type ReactNode, useCallback, useContext, useMemo, useState } from 'react';

export interface ConfirmDialogProps {
    open: boolean;
    /** The question, like "Delete this client?". */
    title: string;
    /** What happens when it's confirmed, as a sentence or two. */
    message?: ReactNode;
    /** Anything else in the dialog, like a password field or an error. */
    children?: ReactNode;
    /** A red confirm button, for deletes and other things that can't be undone. */
    danger?: boolean;
    confirmLabel?: string;
    cancelLabel?: string;
    /** Shows a spinner on the confirm button, and keeps the dialog from being closed, while the action runs. */
    loading?: boolean;
    /** Hides Cancel, for a notice that only needs an OK. */
    hideCancel?: boolean;
    onConfirm: () => void;
    onClose: () => void;
}

/** A Corex UI modal that asks before something happens. */
export function ConfirmDialog({
    open,
    title,
    message,
    children,
    danger = false,
    confirmLabel = 'Confirm',
    cancelLabel = 'Cancel',
    loading = false,
    hideCancel = false,
    onConfirm,
    onClose,
}: ConfirmDialogProps) {
    // Closing while the action runs would hide that it's still going...
    const close = () => {
        if (!loading) onClose();
    };

    return (
        <Modal
            heading={title}
            open={open}
            onClose={close}
            primaryAction={{ content: confirmLabel, destructive: danger, loading, onAction: onConfirm }}
            secondaryActions={hideCancel ? [] : [{ content: cancelLabel, disabled: loading, onAction: close }]}
        >
            {typeof message === 'string' ? <Text>{message}</Text> : message}
            {children}
        </Modal>
    );
}

export interface ConfirmOptions {
    title: string;
    message?: ReactNode;
    danger?: boolean;
    confirmLabel?: string;
    cancelLabel?: string;
    /**
     * Runs when the user confirms. The dialog stays open with a spinner until it settles,
     * and stays open if it fails. Return the promise of an Inertia visit with `visit()`.
     */
    onConfirm?: () => unknown;
}

type Confirm = (options: ConfirmOptions) => void;

const ConfirmContext = createContext<Confirm | undefined>(undefined);

/**
 * Asks with the Corex UI confirm dialog, from anywhere:
 *
 *     const confirm = useConfirm();
 *     confirm({ title: 'Delete it?', message: "This can't be undone.", danger: true, confirmLabel: 'Delete', onConfirm: () => visit(...) });
 */
export function useConfirm(): Confirm {
    const confirm = useContext(ConfirmContext);

    if (!confirm) throw new Error('useConfirm needs the ConfirmProvider around the app.');

    return confirm;
}

interface VisitCallbacks {
    onSuccess: () => void;
    onError: () => void;
    onFinish: () => void;
}

/**
 * Starts an Inertia visit (router.delete, form.delete, ...) and gives back a promise that resolves
 * when it succeeds and rejects when it fails, for the `onConfirm` of `useConfirm`:
 *
 *     onConfirm: () => visit((callbacks) => router.delete('/whatsapp/clients/1', callbacks))
 */
export function visit(start: (callbacks: VisitCallbacks) => void): Promise<void> {
    return new Promise((resolve, reject) => {
        let failed = false;

        start({
            onSuccess: () => {
                failed = false;
            },
            onError: () => {
                failed = true;
            },
            onFinish: () => {
                if (failed) reject(new Error('The visit failed.'));
                else resolve();
            },
        });
    });
}

/** Holds the one confirm dialog of the app, which `useConfirm` opens. */
export function ConfirmProvider({ children }: { children: ReactNode }) {
    const [options, setOptions] = useState<ConfirmOptions>();
    const [open, setOpen] = useState(false);
    const [loading, setLoading] = useState(false);

    const confirm = useCallback<Confirm>((next) => {
        setOptions(next);
        setLoading(false);
        setOpen(true);
    }, []);

    async function run() {
        if (!options || loading) return;

        if (!options.onConfirm) {
            setOpen(false);
            return;
        }

        setLoading(true);
        try {
            await options.onConfirm();
            setOpen(false);
        } catch {
            // The action failed, so the dialog stays open and the user can try again or cancel.
        } finally {
            setLoading(false);
        }
    }

    const value = useMemo(() => confirm, [confirm]);

    return (
        <ConfirmContext.Provider value={value}>
            {children}
            <ConfirmDialog
                open={open}
                title={options?.title ?? ''}
                message={options?.message}
                danger={options?.danger}
                confirmLabel={options?.confirmLabel}
                cancelLabel={options?.cancelLabel}
                loading={loading}
                onConfirm={() => void run()}
                onClose={() => setOpen(false)}
            />
        </ConfirmContext.Provider>
    );
}
