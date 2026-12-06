import { PasswordField } from '@xco-agency/corex-ui';
import { type ComponentProps, useLayoutEffect, useRef, useState } from 'react';

import { CopyButton } from '@/components/copy-button';

type Props = ComponentProps<typeof PasswordField> & {
    value: string;
    /** What the copy button says it copies. */
    copyName?: string;
};

interface Spot {
    top: number;
    height: number;
    right: number;
}

/**
 * A password field with a button inside, beside the one that shows the password. Corex doesn't make room for
 * one, so it lies over the field, where the field says that its input and its own button are...
 */
export function CopyablePasswordField({ copyName = 'password', ...props }: Props) {
    const wrapper = useRef<HTMLDivElement>(null);
    const field = useRef<HTMLElement>(null);
    const [spot, setSpot] = useState<Spot>();

    useLayoutEffect(() => {
        const element = field.current;
        if (!element) return;

        function measure() {
            const frame = wrapper.current!.getBoundingClientRect();
            const input = element!.shadowRoot?.querySelector('.input-wrapper')?.getBoundingClientRect();
            const toggle = element!.shadowRoot?.querySelector('.connected-right')?.getBoundingClientRect();
            if (!input || !toggle) return setSpot(undefined);

            setSpot({
                top: input.top - frame.top,
                height: input.height,
                right: frame.right - (toggle.width > 0 ? toggle.left : input.right),
            });
        }

        measure();

        const observer = new ResizeObserver(measure);
        observer.observe(element);

        return () => observer.disconnect();
    }, []);

    return (
        <div ref={wrapper} className="relative">
            <PasswordField ref={field} {...props} />
            {spot && (
                <div
                    style={{ top: spot.top, height: spot.height, right: spot.right }}
                    className="absolute flex items-center"
                >
                    <CopyButton name={copyName} value={props.value} />
                </div>
            )}
        </div>
    );
}
