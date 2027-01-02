import { Button, DatePickerCalendar, Popover, usePopover } from '@xco-agency/corex-ui';
import { useEffect, useRef, useState } from 'react';

interface Props {
    id: string;
    value: string;
    today: string;
    onChange: (date: string) => void;
    error?: string;
}

export function PersonalExpenseDatePicker({ id, value, today, onChange, error }: Props) {
    const [view, setView] = useState<string | undefined>();
    const container = useRef<HTMLDivElement>(null);

    useEffect(() => {
        const element = container.current!;
        // Closing the calendar must not also close the edit modal around it.
        const stop = (event: Event) => {
            if ((event as Event & { command?: string }).command === '--hide') event.stopPropagation();
        };
        element.addEventListener('command', stop);
        return () => element.removeEventListener('command', stop);
    }, []);
    const [y, m, d] = value.split('-');
    const display = value ? `${d}/${m}/${y}` : 'Select date';

    return (
        <div ref={container} className="flex min-w-0 flex-col gap-1">
            <label htmlFor={id} className="text-[13px] font-medium text-neutral-700">
                Date
            </label>
            <Popover id={`${id}-picker`}>
                <Popover.Trigger>
                    <Button
                        id={id}
                        type="button"
                        variant="secondary"
                        icon="calendar"
                        fullWidth
                        accessibilityLabel={`Date: ${display}`}
                    >
                        {display}
                    </Button>
                </Popover.Trigger>
                <Popover.Content maxBlockSize="none" onShow={() => setView(value || today)}>
                    <Calendar
                        id={id}
                        value={value}
                        today={today}
                        view={view ?? (value || today)}
                        onViewChange={setView}
                        onChange={onChange}
                    />
                </Popover.Content>
            </Popover>
            {error && (
                <p id={`${id}-error`} role="alert" className="text-xs text-red-600">
                    {error}
                </p>
            )}
        </div>
    );
}

function Calendar({
    id,
    value,
    today,
    view,
    onViewChange,
    onChange,
}: Omit<Props, 'error'> & { view: string; onViewChange: (view: string) => void }) {
    const { close } = usePopover();

    function select(date: string) {
        if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) return;
        onChange(date);
        close();
        document.getElementById(id)?.focus();
    }

    return (
        <div className="w-[300px] max-w-[calc(100vw-32px)] p-1">
            <DatePickerCalendar
                type="single"
                visibleMonths={1}
                startDate={value}
                endDate={value}
                viewDate={view}
                onViewChange={onViewChange}
                onChange={(selected) => {
                    if (typeof selected === 'string') select(selected);
                    else if (selected.start) select(selected.start);
                }}
            />
            <div className="mt-1 flex justify-end border-t border-neutral-200 pt-2">
                <Button type="button" variant="tertiary" onClick={() => select(today)}>
                    Today
                </Button>
            </div>
        </div>
    );
}
