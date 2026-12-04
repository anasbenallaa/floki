import { Combobox, useCombobox } from '@xco-agency/corex-ui';
import { type KeyboardEvent, useEffect, useEffectEvent, useId, useMemo, useRef, useState } from 'react';

import { type Country, countryName, findCountries } from '@/lib/countries';

interface Props {
    /** The code of the country, or nothing yet. */
    value: string;
    onChange: (code: string) => void;
    error?: string;
}

export function CountryField({ value, onChange, error }: Props) {
    const id = useId();
    const input = useRef<HTMLInputElement>(null);
    const [open, setOpen] = useState(false);
    const [search, setSearch] = useState('');
    const name = value && countryName(value);
    const chosen = useMemo(() => (value ? { code: value, name: countryName(value) } : null), [value]);

    const found = useMemo(() => {
        const countries = findCountries(search);

        return chosen && !search ? [chosen, ...countries.filter(({ code }) => code !== chosen.code)] : countries;
    }, [search, chosen]);

    // Typing replaces the country that was just chosen...
    useEffect(() => {
        if (!open && document.activeElement === input.current) input.current?.select();
    }, [open]);

    function toggle(open: boolean) {
        setOpen(open);
        if (!open) setSearch('');
    }

    function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
        if (!open) return;

        if (event.key === 'Tab') toggle(false);

        // Without a country to choose, it would save the form...
        const hasChoice = found.length > 0 && event.currentTarget.hasAttribute('aria-activedescendant');
        if (event.key === 'Enter' && !hasChoice) event.preventDefault();
    }

    return (
        <div className="combobox-field">
            <label htmlFor={id}>Country</label>
            <Combobox
                items={found}
                filter={false}
                value={chosen}
                onValueChange={(country?: Country) => country && onChange(country.code)}
                inputValue={search}
                onInputValueChange={setSearch}
                open={open}
                onOpenChange={toggle}
            >
                <Combobox.Input
                    ref={input}
                    id={id}
                    className="combobox-box"
                    value={open ? search : name}
                    placeholder={name || 'Choose a country'}
                    error={error}
                    onKeyDown={onKeyDown}
                />
                <Combobox.Content>
                    <Combobox.List aria-label="Countries">
                        <Countries key={search} />
                    </Combobox.List>
                    <Combobox.Empty>No countries found.</Combobox.Empty>
                </Combobox.Content>
            </Combobox>
        </div>
    );
}

const batch = 20;

/** Starts with a few countries, and loads more while scrolling. */
function Countries() {
    const { filteredItems, highlightedIndex } = useCombobox<Country>();
    const highlighted = useRef<HTMLDivElement>(null);
    const [count, setCount] = useState(batch);
    const loaded = Math.max(count, highlightedIndex + 1);

    // The arrow keys highlight countries that are out of sight, unlike the mouse...
    useEffect(() => {
        if (!highlighted.current?.matches(':hover')) highlighted.current?.scrollIntoView({ block: 'nearest' });
    }, [highlightedIndex]);

    return (
        <>
            {filteredItems.slice(0, loaded).map((country, index) => (
                <div key={country.code} ref={index === highlightedIndex ? highlighted : undefined} role="none">
                    <Combobox.Item value={country}>{country.name}</Combobox.Item>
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
