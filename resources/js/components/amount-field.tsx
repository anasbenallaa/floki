import { TextField } from '@xco-agency/corex-ui';
import { type ComponentProps, useEffect, useImperativeHandle, useRef } from 'react';

interface Props extends Omit<ComponentProps<typeof TextField>, 'prefix' | 'multiline' | 'autoComplete'> {
    currency: string;
    /** Whether it may be below zero. */
    signed?: boolean;
}

/** Takes decimals with a comma too, which the money field of Corex drops: it makes 1200,50 into 120050. */
export function AmountField({ ref, currency, signed = false, ...props }: Props) {
    const field = useRef<HTMLElement>(null);

    useImperativeHandle(ref, () => field.current!);

    // Phones open their number keys for it, which text fields can't ask for. They have no minus...
    useEffect(() => {
        if (signed) return;

        const frame = requestAnimationFrame(() =>
            field.current?.shadowRoot?.querySelector('input')?.setAttribute('inputmode', 'decimal'),
        );

        return () => cancelAnimationFrame(frame);
    }, [signed]);

    return <TextField ref={field} prefix={currency} autoComplete="off" {...props} />;
}
