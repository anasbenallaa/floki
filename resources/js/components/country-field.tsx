import { useCallback } from 'react';

import { ComboboxField } from '@/components/combobox-field';
import { findCountries } from '@/lib/countries';

interface Props {
    /** The code of the country, or nothing yet. */
    value: string;
    onChange: (code: string) => void;
    error?: string;
}

export function CountryField({ value, ...field }: Props) {
    // The list is long, so it starts with the chosen country...
    const find = useCallback(
        (search: string) => {
            const isChosen = (country: { value: string }) => !search && country.value === value;

            return findCountries(search).sort((a, b) => Number(isChosen(b)) - Number(isChosen(a)));
        },
        [value],
    );

    return <ComboboxField label="Country" placeholder="Choose a country" find={find} value={value} {...field} />;
}
