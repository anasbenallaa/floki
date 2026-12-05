import { useForm } from '@inertiajs/react';
import { BlockStack, Card, FormLayout, TextField } from '@xco-agency/corex-ui';

import { AccountsCard } from '@/components/accounts/accounts-card';
import { CountryField } from '@/components/country-field';
import { DateField } from '@/components/date-field';
import { type Document, DocumentsCard, type DocumentType } from '@/components/documents-card';
import { EditForm } from '@/components/edit-form';
import { ImageCard } from '@/components/image-card';
import { Page } from '@/components/page';
import { SignatureCard } from '@/components/signature-card';
import type { Account, Rates } from '@/lib/accounts';
import { type ImageValue, saveOrganization } from '@/lib/organization-form';
import type { Organization } from '@/types';

interface Props {
    organization: Organization;
    accounts: Account[];
    rates?: Rates;
    documents: Document[];
    documentTypes: DocumentType[];
}

export default function LLC({ organization, accounts, rates, documents, documentTypes }: Props) {
    const form = useForm({
        logo: organization.logo_path as ImageValue,
        signature: organization.signature_path as ImageValue,
        name: organization.name ?? '',
        ein: organization.ein ?? '',
        formed_on: organization.formed_on ?? '',
        state: organization.state ?? 'WY',
        fiscal_year_end: organization.fiscal_year_end ?? '12-31',
        address: organization.address ?? '',
        city: organization.city ?? '',
        zip_code: organization.zip_code ?? '',
        agent_name: organization.agent_name ?? '',
        agent_renews_on: organization.agent_renews_on ?? '',
        agent_address: organization.agent_address ?? '',
        owner_name: organization.owner_name ?? '',
        owner_country: organization.owner_country ?? '',
        owner_tax_id: organization.owner_tax_id ?? '',
        owner_tin: organization.owner_tin ?? '',
        owner_address: organization.owner_address ?? '',
    });

    return (
        <Page heading="LLC">
            <div className="@container">
                <div className="grid items-start gap-4 @3xl:grid-cols-[minmax(0,1fr)_20rem]">
                    <div className="flex min-w-0 flex-col gap-4">
                        <EditForm form={form} onSave={() => saveOrganization(form, '/settings/llc')}>
                            <Card heading="Company">
                                <FormLayout>
                                    <FormLayout.Group>
                                        <TextField
                                            label="Legal name"
                                            value={form.data.name}
                                            onChange={(name) => form.setData('name', name)}
                                            error={form.errors.name}
                                            autoComplete="off"
                                            required
                                        />
                                        <TextField
                                            label="EIN"
                                            placeholder="12-3456789"
                                            value={form.data.ein}
                                            onChange={(ein) => form.setData('ein', ein)}
                                            error={form.errors.ein}
                                            autoComplete="off"
                                        />
                                    </FormLayout.Group>
                                    <FormLayout.Group>
                                        <DateField
                                            label="Formed on"
                                            value={form.data.formed_on}
                                            onChange={(date) => form.setData('formed_on', date)}
                                            error={form.errors.formed_on}
                                        />
                                        <TextField
                                            label="Fiscal year end (MM-DD)"
                                            value={form.data.fiscal_year_end}
                                            onChange={(day) => form.setData('fiscal_year_end', day)}
                                            error={form.errors.fiscal_year_end}
                                            autoComplete="off"
                                        />
                                    </FormLayout.Group>
                                    <TextField
                                        label="Mailing address"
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
                                        <TextField
                                            label="State"
                                            maxLength={2}
                                            value={form.data.state}
                                            onChange={(state) => form.setData('state', state.toUpperCase())}
                                            error={form.errors.state}
                                            autoComplete="off"
                                        />
                                        <TextField
                                            label="ZIP code"
                                            value={form.data.zip_code}
                                            onChange={(zip) => form.setData('zip_code', zip)}
                                            error={form.errors.zip_code}
                                            autoComplete="off"
                                        />
                                    </FormLayout.Group>
                                </FormLayout>
                            </Card>
                            <Card heading="Registered agent">
                                <FormLayout>
                                    <FormLayout.Group>
                                        <TextField
                                            label="Name"
                                            value={form.data.agent_name}
                                            onChange={(name) => form.setData('agent_name', name)}
                                            error={form.errors.agent_name}
                                            autoComplete="off"
                                        />
                                        <DateField
                                            label="Renewal date"
                                            value={form.data.agent_renews_on}
                                            onChange={(date) => form.setData('agent_renews_on', date)}
                                            error={form.errors.agent_renews_on}
                                        />
                                    </FormLayout.Group>
                                    <TextField
                                        label="Address"
                                        multiline={2}
                                        value={form.data.agent_address}
                                        onChange={(address) => form.setData('agent_address', address)}
                                        error={form.errors.agent_address}
                                        autoComplete="off"
                                    />
                                </FormLayout>
                            </Card>
                            <Card heading="Owner (related party)" tooltip="The foreign owner reported on Form 5472.">
                                <FormLayout>
                                    <FormLayout.Group>
                                        <TextField
                                            label="Name"
                                            value={form.data.owner_name}
                                            onChange={(name) => form.setData('owner_name', name)}
                                            error={form.errors.owner_name}
                                            autoComplete="off"
                                        />
                                        <CountryField
                                            value={form.data.owner_country}
                                            onChange={(country) => form.setData('owner_country', country)}
                                            error={form.errors.owner_country}
                                        />
                                    </FormLayout.Group>
                                    <FormLayout.Group>
                                        <TextField
                                            label="Foreign tax ID"
                                            value={form.data.owner_tax_id}
                                            onChange={(id) => form.setData('owner_tax_id', id)}
                                            error={form.errors.owner_tax_id}
                                            autoComplete="off"
                                        />
                                        <TextField
                                            label="US TIN (if any)"
                                            value={form.data.owner_tin}
                                            onChange={(tin) => form.setData('owner_tin', tin)}
                                            error={form.errors.owner_tin}
                                            autoComplete="off"
                                        />
                                    </FormLayout.Group>
                                    <TextField
                                        label="Address"
                                        multiline={2}
                                        value={form.data.owner_address}
                                        onChange={(address) => form.setData('owner_address', address)}
                                        error={form.errors.owner_address}
                                        autoComplete="off"
                                    />
                                </FormLayout>
                            </Card>
                        </EditForm>
                        {/* Outside the form, as the cards for accounts and documents have forms of their own... */}
                        <AccountsCard accounts={accounts} rates={rates} />
                    </div>
                    {/* Stays in view below the header while the form scrolls, when the two sit side by side... */}
                    <div className="@3xl:sticky @3xl:top-17">
                        <BlockStack gap="base">
                            <ImageCard
                                name="Logo"
                                value={form.data.logo}
                                error={form.errors.logo}
                                onChange={(logo) => form.setData('logo', logo)}
                            />
                            <SignatureCard
                                value={form.data.signature}
                                error={form.errors.signature}
                                onChange={(signature) => form.setData('signature', signature)}
                            />
                            <DocumentsCard documents={documents} types={documentTypes} />
                        </BlockStack>
                    </div>
                </div>
            </div>
        </Page>
    );
}
