import { DateField as CorexDateField, type DateFieldPropsType } from '@xco-agency/corex-ui';
import { useEffect, useEffectEvent, useRef, useState } from 'react';

type Props = Omit<DateFieldPropsType, 'onChange'> & { onChange: (date: string) => void };

/** Corex only tells about dates that are typed, and not about those that are picked in the calendar. */
export function DateField({ onChange, ...props }: Props) {
    const field = useRef<HTMLElement & { value: string }>(null);
    // The calendar would open on the current month...
    const [month] = useState(props.value?.slice(0, 7) || undefined);
    const pick = useEffectEvent(() => onChange(field.current!.value));

    useEffect(() => {
        const element = field.current!;
        const listener = () => pick();

        element.addEventListener('change', listener);

        return () => element.removeEventListener('change', listener);
    }, []);

    return (
        <CorexDateField
            ref={field}
            view={month}
            {...props}
            // It says that it may get an event instead of the date, but it never does...
            onChange={(date) => onChange(date as string)}
        />
    );
}
