import { Combobox, useCombobox } from '@xco-agency/corex-ui';
import {
    type KeyboardEvent,
    type ReactNode,
    type Ref,
    useEffect,
    useEffectEvent,
    useId,
    useImperativeHandle,
    useMemo,
    useRef,
    useState,
} from 'react';

export interface Option {
    value: string;
    label: string;
    icon?: ReactNode;
}

interface Props {
    ref?: Ref<HTMLElement>;
    label: string;
    /** Returns the options for a search, or all of them without one. A new function starts the list over. */
    find: (search: string) => Option[];
    /** The value of the chosen option, or nothing yet. */
    value: string;
    onChange: (value: string) => void;
    placeholder?: string;
    details?: string;
    error?: string;
}

/** A field to choose an option in, which also searches them. */
export function ComboboxField({ ref, label, find, value, onChange, placeholder, details, error }: Props) {
    const id = useId();
    const input = useRef<HTMLInputElement>(null);
    const hasChosen = useRef(false);
    const [open, setOpen] = useState(false);
    const [search, setSearch] = useState('');
    const found = useMemo(() => find(search), [find, search]);
    const chosen = useMemo(() => find('').find((option) => option.value === value) ?? null, [find, value]);

    useImperativeHandle(ref, () => input.current!);

    // Typing replaces the option that was just chosen...
    useEffect(() => {
        if (!open && document.activeElement === input.current) input.current?.select();
    }, [open]);

    function toggle(open: boolean) {
        hasChosen.current = false;
        setOpen(open);
        if (!open) setSearch('');
    }

    function choose(option?: Option) {
        if (!option) return;

        hasChosen.current = true;
        onChange(option.value);
    }

    /** Closes the list, where an option that is written in full counts as chosen. */
    function leave() {
        const text = search.trim().toLowerCase();

        if (!hasChosen.current) choose(found.find(({ label }) => label.toLowerCase() === text));
        toggle(false);
    }

    const close = useEffectEvent(() => toggle(false));

    // A dialog around the field would close as well, as it gets the key before React does...
    useEffect(() => {
        const field = input.current;
        if (!open || !field) return;

        function onEscape(event: globalThis.KeyboardEvent) {
            if (event.key !== 'Escape') return;

            event.preventDefault();
            event.stopPropagation();
            close();
        }

        field.addEventListener('keydown', onEscape);

        return () => field.removeEventListener('keydown', onEscape);
    }, [open]);

    function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
        if (!open) return;

        if (event.key === 'Tab') leave();

        // Without an option to choose, it would save the form...
        const hasChoice = found.length > 0 && event.currentTarget.hasAttribute('aria-activedescendant');
        if (event.key === 'Enter' && !hasChoice) event.preventDefault();
    }

    return (
        <div className="combobox-field">
            <label htmlFor={id}>{label}</label>
            <Combobox
                items={found}
                filter={false}
                value={chosen}
                onValueChange={choose}
                inputValue={search}
                onInputValueChange={setSearch}
                open={open}
                onOpenChange={(open) => (open ? toggle(true) : leave())}
            >
                <Combobox.Input
                    ref={input}
                    id={id}
                    className="combobox-box"
                    value={open ? search : (chosen?.label ?? '')}
                    placeholder={chosen?.label ?? placeholder}
                    helpText={details}
                    error={error}
                    onKeyDown={onKeyDown}
                />
                {/* Corex keeps it inside of dialogs, where a higher one would cover the field... */}
                <Combobox.Content maxHeight={256}>
                    <Combobox.List aria-label={label}>
                        <Options key={search} />
                    </Combobox.List>
                    <Combobox.Empty>Nothing found.</Combobox.Empty>
                </Combobox.Content>
            </Combobox>
        </div>
    );
}

const batch = 20;

/** Starts with a few options, and loads more while scrolling. */
function Options() {
    const { filteredItems, highlightedIndex } = useCombobox<Option>();
    const highlighted = useRef<HTMLDivElement>(null);
    const [count, setCount] = useState(batch);
    const loaded = Math.max(count, highlightedIndex + 1);

    // The arrow keys highlight options that are out of sight, unlike the mouse...
    useEffect(() => {
        if (!highlighted.current?.matches(':hover')) highlighted.current?.scrollIntoView({ block: 'nearest' });
    }, [highlightedIndex]);

    return (
        <>
            {filteredItems.slice(0, loaded).map((option, index) => (
                <div key={option.value} ref={index === highlightedIndex ? highlighted : undefined} role="none">
                    <Combobox.Item value={option}>
                        {option.icon ? (
                            <div className="flex items-center gap-2">
                                {option.icon}
                                {option.label}
                            </div>
                        ) : (
                            option.label
                        )}
                    </Combobox.Item>
                </div>
            ))}
            {loaded < filteredItems.length && <LoadMore key={loaded} onReach={() => setCount(loaded + batch)} />}
        </>
    );
}

/** Reaches up from the end of a list, to load more of it before the end is in sight. */
function LoadMore({ onReach }: { onReach: () => void }) {
    const element = useRef<HTMLDivElement>(null);
    const reach = useEffectEvent(onReach);

    useEffect(() => {
        const observer = new IntersectionObserver(([entry]) => entry.isIntersecting && reach());

        observer.observe(element.current!);

        return () => observer.disconnect();
    }, []);

    return <div ref={element} aria-hidden className="pointer-events-none -mt-60 h-60 shrink-0" />;
}
