import { FormLayout } from '@xco-agency/corex-ui';
import type { KeyboardEvent, ReactNode } from 'react';

interface Props {
    processing: boolean;
    onSubmit: () => void;
    children: ReactNode;
}

export function Form({ processing, onSubmit, children }: Props) {
    // Browsers don't submit a form on Enter when its inputs are inside web components...
    function submitOnEnter(event: KeyboardEvent<HTMLFormElement>) {
        // A list that's open chooses with Enter...
        if (event.defaultPrevented) return;

        const field = event.nativeEvent.composedPath()[0];

        if (event.key === 'Enter' && !event.nativeEvent.isComposing && field instanceof HTMLInputElement) {
            event.preventDefault();
            event.currentTarget.requestSubmit();
        }
    }

    return (
        <form
            noValidate
            onKeyDown={submitOnEnter}
            onSubmit={(event) => {
                event.preventDefault();
                if (!processing) onSubmit();
            }}
        >
            <FormLayout>{children}</FormLayout>
        </form>
    );
}
