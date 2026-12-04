import { router, useForm, usePage } from '@inertiajs/react';
import { Button, Icon, IconTile, ProgressBar, Selectable, Text, TextField, Transition } from '@xco-agency/corex-ui';
import { type ReactNode, useState } from 'react';

import { Form } from '@/components/form';
import { DesignPreview } from '@/components/invoices/design-preview';
import { Page } from '@/components/page';
import type { OrganizationType } from '@/lib/invoices/invoice';
import { stylesFor } from '@/lib/invoices/presets';
import type { InvoiceOrganization } from '@/lib/invoices/variables';
import { sidebarPage } from '@/lib/pages';

const descriptions: Record<OrganizationType, string> = {
    'self-employed': 'Your activity in Morocco, with your ICE and amounts in dirhams.',
    llc: 'Your company in the USA, with its EIN and amounts in dollars.',
};

/** The type is in the URL once it's chosen, so browsers can go back to the first step. */
export default function NewInvoiceDesign({ organizations }: { organizations: InvoiceOrganization[] }) {
    const query = usePage().url.split('?')[1];
    const type = new URLSearchParams(query).get('organization');
    const organization = organizations.find((organization) => organization.type === type);

    function open(query = '') {
        router.push({ url: `/settings/invoices/create${query}`, preserveState: true });
    }

    return (
        <Page heading="Create design" inlineSize="large">
            {organization ? (
                <TemplateStep key={organization.type} organization={organization} onBack={() => open()} />
            ) : (
                <TypeStep organizations={organizations} onContinue={(type) => open(`?organization=${type}`)} />
            )}
        </Page>
    );
}

interface TypeProps {
    organizations: InvoiceOrganization[];
    onContinue: (type: string) => void;
}

function TypeStep({ organizations, onContinue }: TypeProps) {
    const [type, setType] = useState<string>();

    return (
        <Step
            number={1}
            heading="Who sends the invoice?"
            description="The design shows the details, logo and signature from its settings."
            actions={
                <Button variant="primary" inlineSize="fill" disabled={!type} onClick={() => onContinue(type!)}>
                    Continue
                </Button>
            }
        >
            <Selectable.Group accessibilityLabel="Type" value={type ? [type] : []} onChange={([type]) => setType(type)}>
                <div className="mx-auto grid max-w-140 gap-4 sm:grid-cols-2">
                    {organizations.map(({ type, label }) => (
                        <Selectable key={type} value={type} accessibilityLabel={label} borderRadius="large" indicator>
                            <div className="flex h-full flex-col items-start gap-3 rounded-2xl p-5 ring-1 ring-neutral-200">
                                <IconTile size="large" tone="neutral">
                                    <Icon source={sidebarPage(`/settings/${type}`)!.icon} />
                                </IconTile>
                                <div>
                                    <div className="text-[14px] leading-6 font-semibold text-neutral-950">{label}</div>
                                    <div className="leading-5 text-neutral-600">{descriptions[type]}</div>
                                </div>
                            </div>
                        </Selectable>
                    ))}
                </div>
            </Selectable.Group>
        </Step>
    );
}

interface TemplateProps {
    organization: InvoiceOrganization;
    onBack: () => void;
}

function TemplateStep({ organization, onBack }: TemplateProps) {
    const [templates] = useState(() =>
        stylesFor(organization.type).map(({ name, create }) => ({ name, layout: create(organization.type) })),
    );
    const [chosen, setChosen] = useState(templates[0]);
    const form = useForm({ name: chosen.name });

    function choose(template: typeof chosen) {
        // A name of the user's own stays...
        if (form.data.name === chosen.name) form.setData('name', template.name);

        setChosen(template);
    }

    function submit() {
        form.transform((data) => ({ ...data, organization: organization.type, layout: chosen.layout }));
        form.post('/settings/invoices');
    }

    return (
        <Form processing={form.processing} onSubmit={submit}>
            <Step
                number={2}
                heading="Pick a template"
                description={`This is how your ${organization.label} invoice will look. You can change everything in the editor.`}
                actions={
                    <>
                        <Button variant="tertiary" icon="arrow-left" onClick={onBack}>
                            Back
                        </Button>
                        <Button variant="primary" inlineSize="fill" loading={form.processing} onClick={submit}>
                            Create design
                        </Button>
                    </>
                }
            >
                <Selectable.Group
                    accessibilityLabel="Template"
                    value={[chosen.name]}
                    onChange={([name]) => choose(templates.find((template) => template.name === name)!)}
                >
                    <div className="flex flex-wrap justify-center gap-4">
                        {templates.map(({ name, layout }) => (
                            <div key={name} className="w-50 max-sm:w-[calc(50%-8px)]">
                                <Selectable value={name} accessibilityLabel={name} borderRadius="large" indicator>
                                    <div className="overflow-hidden rounded-2xl ring-1 ring-neutral-200">
                                        <DesignPreview layout={layout} organization={organization} />
                                        <div
                                            aria-hidden
                                            className="border-t border-neutral-200 px-4 py-3 font-medium text-neutral-950"
                                        >
                                            {name}
                                        </div>
                                    </div>
                                </Selectable>
                            </div>
                        ))}
                    </div>
                </Selectable.Group>
                <div className="mx-auto w-full max-w-105">
                    <TextField
                        label="Name"
                        value={form.data.name}
                        onChange={(name) => form.setData('name', name)}
                        error={form.errors.name}
                        maxLength={100}
                        autoComplete="off"
                    />
                </div>
            </Step>
        </Form>
    );
}

interface StepProps {
    number: number;
    heading: string;
    description: string;
    actions: ReactNode;
    children: ReactNode;
}

/** Looks like the onboarding of Corex. */
function Step({ number, heading, description, actions, children }: StepProps) {
    const steps = 2;
    const label = `Step ${number} of ${steps}`;

    return (
        <div className="flex flex-col gap-10 pt-4 pb-10 text-[13px]">
            <div className="flex items-center justify-center gap-4">
                <div className="w-22.5">
                    <ProgressBar value={number - 1} max={steps} tone="success" accessibilityLabel={label} />
                </div>
                <Text color="subdued">{label}</Text>
            </div>
            <Transition animate="fade-up">
                <div className="flex flex-col gap-8">
                    <div className="mx-auto flex max-w-130 flex-col gap-1.5 text-center">
                        <h2 className="text-[20px] leading-7 font-semibold text-neutral-950">{heading}</h2>
                        <p className="leading-5 text-balance text-neutral-600">{description}</p>
                    </div>
                    {children}
                    <div className="mx-auto flex w-full max-w-105 items-center gap-4">{actions}</div>
                </div>
            </Transition>
        </div>
    );
}
