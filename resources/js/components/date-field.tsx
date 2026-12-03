import { DateField as CorexDateField, type DateFieldPropsType } from '@xco-agency/corex-ui';

type Props = Omit<DateFieldPropsType, 'onChange'> & { onChange: (date: string) => void };

/** Corex says that onChange may get an event instead of the date, but it never does. */
export function DateField({ onChange, ...props }: Props) {
    return <CorexDateField {...props} onChange={(date) => onChange(date as string)} />;
}
