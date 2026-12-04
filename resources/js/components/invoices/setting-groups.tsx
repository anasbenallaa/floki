import { ColorField, Icon, NumberField, RangeSlider, Segment, Select, Switch } from '@xco-agency/corex-ui';
import { type ReactNode, useState } from 'react';

import { ImageSetting } from '@/components/invoices/image-setting';
import { TextSetting } from '@/components/invoices/text-setting';
import type { Field, FieldGroup, Settings } from '@/lib/invoices/blocks';
import type { VariableGroup } from '@/lib/invoices/variables';

type Value = Settings[string];

interface Props {
    groups: FieldGroup[];
    settings: Settings;
    /** What "accent" and no color stand for. */
    colors: { color: string; accent: string };
    variables: VariableGroup[];
    settingsURL: string;
    imagesURL: string;
    onChange: (key: string, value: Value) => void;
}

export function SettingGroups({ groups, settings, onChange, ...context }: Props) {
    return groups.map(({ heading, fields }) => (
        <section
            key={heading}
            aria-label={heading}
            className="flex flex-col gap-3 border-neutral-200 px-5 py-4 not-first:border-t"
        >
            <h3 className="font-semibold text-neutral-950">{heading}</h3>
            {fields
                .filter(({ when }) => !when || when(settings))
                .map((field) => (
                    <SettingField
                        key={field.key}
                        {...context}
                        field={field}
                        value={settings[field.key]}
                        onChange={(value) => onChange(field.key, value)}
                    />
                ))}
        </section>
    ));
}

interface FieldProps extends Omit<Props, 'groups' | 'settings' | 'onChange'> {
    field: Field;
    value: Value;
    onChange: (value: Value) => void;
}

function SettingField({ field, value, colors, variables, settingsURL, imagesURL, onChange }: FieldProps) {
    const hidden = { label: field.label, labelAccessibilityVisibility: 'exclusive' } as const;

    switch (field.type) {
        case 'text':
            return (
                <TextSetting
                    label={field.label}
                    value={String(value)}
                    multiline={field.multiline}
                    placeholder={field.placeholder}
                    variables={field.variables ? variables : undefined}
                    settingsURL={settingsURL}
                    onChange={onChange}
                />
            );
        case 'range':
            return (
                <Row label={field.label}>
                    <RangeSetting field={field} value={Number(value)} onChange={onChange} />
                </Row>
            );
        case 'select':
            return (
                <Row label={field.label}>
                    <Select {...hidden} options={field.options} value={String(value)} onChange={onChange} />
                </Row>
            );
        case 'color':
            return <ColorSetting field={field} value={String(value)} colors={colors} onChange={onChange} />;
        case 'image':
            return <ImageSetting label={field.label} value={String(value)} imagesURL={imagesURL} onChange={onChange} />;
        case 'align':
            return (
                <Row label={field.label}>
                    <Segment
                        accessibilityLabel={field.label}
                        inlineSize="fill"
                        options={(['left', 'center', 'right'] as const).map((side) => ({
                            value: side,
                            label: <Icon source={`text-align-${side}`} />,
                            accessibilityLabel: side,
                        }))}
                        value={String(value)}
                        onChange={onChange}
                    />
                </Row>
            );
        case 'toggle':
            return (
                <Row label={field.label}>
                    <div className="flex justify-end">
                        <Switch {...hidden} checked={Boolean(value)} onChange={onChange} />
                    </div>
                </Row>
            );
    }
}

function Row({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex min-h-8 items-center gap-2">
            <span aria-hidden className="w-24 shrink-0 leading-4 text-neutral-600">
                {label}
            </span>
            <div className="min-w-0 flex-1">{children}</div>
        </div>
    );
}

interface RangeProps {
    field: Field & { type: 'range' };
    value: number;
    onChange: (value: number) => void;
}

function RangeSetting({ field: { label, min, max, step = 1, unit }, value, onChange }: RangeProps) {
    // While typing, the number may not be one that's allowed yet...
    const [typed, setTyped] = useState<string>();

    function type(text: string) {
        const number = Number(text);

        setTyped(text);
        if (text !== '' && number >= min) onChange(Math.min(number, max));
    }

    return (
        <div className="flex items-center gap-2.5">
            <div className="min-w-0 flex-1">
                <RangeSlider
                    label={label}
                    labelHidden
                    min={min}
                    max={max}
                    step={step}
                    value={value}
                    onChange={onChange}
                />
            </div>
            <div className="w-18 shrink-0">
                <NumberField
                    label={`${label} in ${unit}`}
                    labelAccessibilityVisibility="exclusive"
                    min={min}
                    max={max}
                    step={step}
                    suffix={unit}
                    value={typed ?? String(value)}
                    onChange={type}
                    onBlur={() => setTyped(undefined)}
                />
            </div>
        </div>
    );
}

interface ColorProps {
    field: Field & { type: 'color' };
    value: string;
    colors: { color: string; accent: string };
    onChange: (value: string) => void;
}

function ColorSetting({ field: { label, without }, value, colors, onChange }: ColorProps) {
    const custom = value !== '' && value !== 'accent';
    const firstCustom = value === 'accent' ? colors.accent : without === 'None' ? '#e5e5e5' : colors.color;

    const field = (
        <ColorField
            label={label}
            labelAccessibilityVisibility="exclusive"
            alpha={false}
            value={value}
            onChange={onChange}
        />
    );

    if (!without) return <Row label={label}>{field}</Row>;

    return (
        <>
            <Row label={label}>
                <Select
                    label={label}
                    labelAccessibilityVisibility="exclusive"
                    options={[
                        { label: without, value: '' },
                        { label: 'Accent color', value: 'accent' },
                        { label: 'Custom', value: 'custom' },
                    ]}
                    value={custom ? 'custom' : value}
                    onChange={(choice) => onChange(choice === 'custom' ? firstCustom : choice)}
                />
            </Row>
            {custom && <Row label="">{field}</Row>}
        </>
    );
}
