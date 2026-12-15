import type { InertiaFormProps } from '@inertiajs/react';
import { Card, EmailField, FormLayout, Icon, Segment, TextField } from '@xco-agency/corex-ui';

import { CountryField } from '@/components/country-field';
import { type ClientData, type ClientRegion, clientStatuses, clientTypes, identifiersOf } from '@/lib/clients';

interface Props {
    form: InertiaFormProps<ClientData>;
    regions: ClientRegion[];
}

/** A SIRET starts with the SIREN of the company, which invoices to it have to say. */
function sirenOf(key: string, text: string) {
    const digits = text.replace(/\s/g, '');

    return key === 'registration_number' && /^\d{14}$/.test(digits) ? `SIREN: ${digits.slice(0, 9)}` : undefined;
}

/** Asks for what clients of the chosen type and country have. */
export function ClientFields({ form, regions }: Props) {
    const { type, country, identifiers } = form.data;
    const isAmerican = country === 'US';

    return (
        <>
            <Card>
                <FormLayout>
                    <Segment
                        label="Client type"
                        inlineSize="fill"
                        options={clientTypes.map(({ value, label, icon }) => ({
                            value,
                            accessibilityLabel: label,
                            label: (
                                <span className="flex items-center justify-center gap-1.5">
                                    <Icon source={icon} />
                                    {label}
                                </span>
                            ),
                        }))}
                        value={type}
                        onChange={(type) => form.setData('type', type)}
                    />
                    <TextField
                        label={type === 'company' ? 'Company name' : 'Full name'}
                        value={form.data.name}
                        onChange={(name) => form.setData('name', name)}
                        error={form.errors.name}
                        autoComplete="off"
                        required
                    />
                    <CountryField
                        value={country}
                        onChange={(country) => form.setData('country', country)}
                        error={form.errors.country}
                    />
                    <Segment
                        label="Status"
                        inlineSize="fill"
                        options={clientStatuses.map(({ value, label }) => ({ value, label }))}
                        value={form.data.status}
                        onChange={(status) => form.setData('status', status)}
                    />
                </FormLayout>
            </Card>
            <Card heading="Identification">
                <div className="grid gap-4 sm:grid-cols-2">
                    {identifiersOf(form.data, regions).map(({ key, label, example, required }) => (
                        <div key={key} className="sm:last:odd:col-span-2">
                            <TextField
                                label={label}
                                placeholder={example && `e.g. ${example}`}
                                value={identifiers[key]}
                                onChange={(number) => form.setData('identifiers', { ...identifiers, [key]: number })}
                                error={form.errors[`identifiers.${key}`]}
                                autoComplete="off"
                                required={required}
                                details={sirenOf(key, identifiers[key] ?? '')}
                            />
                        </div>
                    ))}
                </div>
            </Card>
            <Card heading="Contact">
                <FormLayout>
                    <FormLayout.Group>
                        <EmailField
                            label="Email"
                            value={form.data.email}
                            onChange={(email) => form.setData('email', email)}
                            error={form.errors.email}
                            autoComplete="off"
                        />
                        <TextField
                            label="Phone"
                            value={form.data.phone}
                            onChange={(phone) => form.setData('phone', phone)}
                            error={form.errors.phone}
                            autoComplete="off"
                        />
                    </FormLayout.Group>
                </FormLayout>
            </Card>
            <Card heading="Address">
                <FormLayout>
                    <TextField
                        label="Address"
                        value={form.data.address}
                        onChange={(address) => form.setData('address', address)}
                        error={form.errors.address}
                        autoComplete="off"
                    />
                    <FormLayout.Group>
                        <TextField
                            label="City"
                            value={form.data.city}
                            onChange={(city) => form.setData('city', city)}
                            error={form.errors.city}
                            autoComplete="off"
                        />
                        {isAmerican && (
                            <TextField
                                label="State"
                                placeholder="e.g. NY"
                                maxLength={2}
                                value={form.data.state}
                                onChange={(state) => form.setData('state', state.toUpperCase())}
                                error={form.errors.state}
                                autoComplete="off"
                            />
                        )}
                        <TextField
                            label={isAmerican ? 'ZIP code' : 'Postal code'}
                            value={form.data.zip_code}
                            onChange={(zip) => form.setData('zip_code', zip)}
                            error={form.errors.zip_code}
                            autoComplete="off"
                        />
                    </FormLayout.Group>
                </FormLayout>
            </Card>
        </>
    );
}
