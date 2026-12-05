import { TextField } from '@xco-agency/corex-ui';
import { type ComponentProps, useEffect, useImperativeHandle, useRef } from 'react';

interface Props extends Omit<ComponentProps<typeof TextField>, 'multiline' | 'autoComplete'> {
    /** Whether it may be below zero. */
    signed?: boolean;
}

/** Takes decimals with a comma too, which the number fields of Corex don't: it makes 1200,50 into 120050. */
export function DecimalField({ ref, signed = false, ...props }: Props) {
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

    return <TextField ref={field} autoComplete="off" {...props} />;
}

export function AmountField({ currency, ...props }: Omit<Props, 'prefix'> & { currency: string }) {
    return <DecimalField prefix={currency} {...props} />;
}
