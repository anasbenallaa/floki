import { useForm } from '@inertiajs/react';
import { Button, Card, FormLayout, TextField } from '@xco-agency/corex-ui';

import { DecimalField } from '@/components/amount-field';
import { EditForm } from '@/components/edit-form';
import { sentTariff, tariffData, TariffFields } from '@/components/electricity/tariff-fields';
import { Page } from '@/components/page';
import { type ElectricitySetting, type ElectricityTariff, formatScaled, scaledOrText } from '@/lib/electricity';

interface Props {
    setting: ElectricitySetting;
    defaults: ElectricityTariff;
}

export default function ElectricitySettings({ setting, defaults }: Props) {
    const form = useForm({
        account_name: setting.account_name,
        meter_number: setting.meter_number ?? '',
        starting_index: formatScaled(setting.starting_index, 3).replaceAll(',', ''),
        tariff: tariffData(setting.tariff),
    });

    function save() {
        form.transform((data) => ({
            ...data,
            starting_index: scaledOrText(data.starting_index, 3),
            tariff: sentTariff(data.tariff),
        }));
        form.patch('/settings/electricity', { preserveScroll: true });
    }

    return (
        <Page heading="Electricity">
            <EditForm form={form} onSave={save}>
                <Card heading="Sub-meter" tooltip="Who the receipts are for, and where the first month starts.">
                    <FormLayout>
                        <FormLayout.Group>
                            <TextField
                                label="Name on the receipts"
                                value={form.data.account_name}
                                onChange={(name) => form.setData('account_name', name)}
                                error={form.errors.account_name}
                                maxLength={120}
                                autoComplete="off"
                                required
                            />
                            <TextField
                                label="Meter number (optional)"
                                value={form.data.meter_number}
                                onChange={(number) => form.setData('meter_number', number)}
                                error={form.errors.meter_number}
                                maxLength={64}
                                autoComplete="off"
                            />
                        </FormLayout.Group>
                        <DecimalField
                            label="Starting index (kWh)"
                            value={form.data.starting_index}
                            onChange={(index) => form.setData('starting_index', index)}
                            error={form.errors.starting_index}
                            details="The previous index of the first month. Later months start where the month before them ended."
                            required
                        />
                    </FormLayout>
                </Card>
                <Card
                    heading="Tariff"
                    tooltip="New receipts are calculated with it. Saved ones keep the tariff they were saved with."
                >
                    <div className="flex flex-col gap-4">
                        <TariffFields form={form} />
                        <div>
                            <Button onClick={() => form.setData('tariff', tariffData(defaults))}>
                                Restore the 2026 defaults
                            </Button>
                        </div>
                    </div>
                </Card>
            </EditForm>
        </Page>
    );
}
