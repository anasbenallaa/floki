import { useForm } from '@inertiajs/react';
import { BlockStack, Card, EmailField, FormLayout, TextField } from '@xco-agency/corex-ui';

import { type Document, DocumentsCard, type DocumentType } from '@/components/documents-card';
import { EditForm } from '@/components/edit-form';
import { ImageCard } from '@/components/image-card';
import { Page } from '@/components/page';
import { SignatureCard } from '@/components/signature-card';
import { type ImageValue, saveOrganization } from '@/lib/organization-form';
import type { Organization } from '@/types';

export default function SelfEmployed({
    organization,
    documents,
    documentTypes,
}: {
    organization: Organization;
    documents: Document[];
    documentTypes: DocumentType[];
}) {
    const form = useForm({
        logo: organization.logo_path as ImageValue,
        signature: organization.signature_path as ImageValue,
        stamp: organization.stamp_path as ImageValue,
        name: organization.name ?? '',
        profession: organization.profession ?? '',
        ice: organization.ice ?? '',
        fiscal_id: organization.fiscal_id ?? '',
        cnss: organization.cnss ?? '',
        patente: organization.patente ?? '',
        phone: organization.phone ?? '',
        email: organization.email ?? '',
        address: organization.address ?? '',
        city: organization.city ?? '',
        zip_code: organization.zip_code ?? '',
    });

    return (
        <Page heading="Self-employed">
            <div className="@container">
                <div className="grid items-start gap-4 @3xl:grid-cols-[minmax(0,1fr)_20rem]">
                    <div className="flex min-w-0 flex-col gap-4">
                        <EditForm form={form} onSave={() => saveOrganization(form, '/settings/self-employed')}>
                            <Card heading="Business" tooltip="Your self-employed activity in Morocco.">
                                <FormLayout>
                                    <TextField
                                        label="Name"
                                        value={form.data.name}
                                        onChange={(name) => form.setData('name', name)}
                                        error={form.errors.name}
                                        autoComplete="off"
                                        required
                                    />
                                    <TextField
                                        label="Profession"
                                        details="Your invoices can show it below your name."
                                        value={form.data.profession}
                                        onChange={(profession) => form.setData('profession', profession)}
                                        error={form.errors.profession}
                                        autoComplete="off"
                                    />
                                    <TextField
                                        label="ICE"
                                        details="The 15 digits of your Identifiant Commun de l'Entreprise."
                                        value={form.data.ice}
                                        onChange={(ice) => form.setData('ice', ice)}
                                        error={form.errors.ice}
                                        autoComplete="off"
                                    />
                                    <FormLayout.Group>
                                        <TextField
                                            label="IF"
                                            value={form.data.fiscal_id}
                                            onChange={(id) => form.setData('fiscal_id', id)}
                                            error={form.errors.fiscal_id}
                                            autoComplete="off"
                                        />
                                        <TextField
                                            label="CNSS"
                                            value={form.data.cnss}
                                            onChange={(cnss) => form.setData('cnss', cnss)}
                                            error={form.errors.cnss}
                                            autoComplete="off"
                                        />
                                    </FormLayout.Group>
                                    <TextField
                                        label="Patente"
                                        value={form.data.patente}
                                        onChange={(patente) => form.setData('patente', patente)}
                                        error={form.errors.patente}
                                        autoComplete="off"
                                    />
                                </FormLayout>
                            </Card>
                            <Card heading="Contact">
                                <FormLayout>
                                    <FormLayout.Group>
                                        <TextField
                                            label="Phone"
                                            value={form.data.phone}
                                            onChange={(phone) => form.setData('phone', phone)}
                                            error={form.errors.phone}
                                            autoComplete="off"
                                        />
                                        <EmailField
                                            label="Email"
                                            value={form.data.email}
                                            onChange={(email) => form.setData('email', email)}
                                            error={form.errors.email}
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
                        </EditForm>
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
                            <ImageCard
                                name="Stamp"
                                tooltip="Your cachet, for the Stamp block of your invoice designs. A PNG with a clear background looks best."
                                value={form.data.stamp}
                                error={form.errors.stamp}
                                onChange={(stamp) => form.setData('stamp', stamp)}
                            />
                            <DocumentsCard
                                documents={documents}
                                types={documentTypes}
                                path="/settings/self-employed"
                                tooltip="Attestation auto-entrepreneur (AE), Attestation CNSS and other papers."
                            />
                        </BlockStack>
                    </div>
                </div>
            </div>
        </Page>
    );
}
