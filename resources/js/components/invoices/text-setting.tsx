import { Clickable, FlexPopover, Icon, Link, TextField, Tooltip } from '@xco-agency/corex-ui';
import { useRef, useState } from 'react';

import { PopoverGroup, PopoverItem, PopoverSearch } from '@/components/invoices/popover-list';
import { VariablesField, type VariablesFieldHandle } from '@/components/invoices/variables-field';
import type { VariableGroup } from '@/lib/invoices/variables';
import { hasWords } from '@/lib/search';

interface Props {
    label: string;
    value: string;
    multiline?: boolean;
    placeholder?: string;
    /** The first group has the details of the organization, which can be changed in its settings. */
    variables?: VariableGroup[];
    settingsURL: string;
    onChange: (value: string) => void;
}

/** A text in which variables stand for the details of the organization, the invoice and its customer. */
export function TextSetting({ label, value, multiline = false, placeholder, variables, settingsURL, onChange }: Props) {
    const field = useRef<VariablesFieldHandle>(null);
    const button = useRef<HTMLDivElement>(null);
    const [anchor, setAnchor] = useState<HTMLElement | null>(null);

    return (
        <div className="flex flex-col gap-1">
            <div className="flex items-center justify-between">
                <span aria-hidden className="text-neutral-600">
                    {label}
                </span>
                {variables && (
                    <div ref={button}>
                        <Tooltip content="Insert a variable">
                            <Clickable
                                accessibilityLabel={`Insert a variable in ${label}`}
                                borderRadius="base"
                                onClick={() => setAnchor(anchor ? null : button.current)}
                            >
                                <div className="flex size-7 items-center justify-center">
                                    <Icon source="database-add" color="subdued" />
                                </div>
                            </Clickable>
                        </Tooltip>
                    </div>
                )}
            </div>
            {variables ? (
                <VariablesField
                    ref={field}
                    label={label}
                    value={value}
                    multiline={multiline}
                    variables={variables}
                    onChange={onChange}
                    onVariable={setAnchor}
                />
            ) : (
                <TextField
                    label={label}
                    labelAccessibilityVisibility="exclusive"
                    placeholder={placeholder}
                    autoComplete="off"
                    value={value}
                    onChange={onChange}
                />
            )}
            {variables && anchor && (
                <VariablesMenu
                    anchor={anchor}
                    variables={variables}
                    settingsURL={settingsURL}
                    onChoose={(key) => {
                        setAnchor(null);
                        field.current?.insert(key);
                    }}
                    onClose={() => setAnchor(null)}
                />
            )}
        </div>
    );
}

interface MenuProps {
    anchor: HTMLElement;
    variables: VariableGroup[];
    settingsURL: string;
    onChoose: (key: string) => void;
    onClose: () => void;
}

function VariablesMenu({ anchor, variables, settingsURL, onChoose, onClose }: MenuProps) {
    const [search, setSearch] = useState('');

    const found = variables
        .map(({ heading, variables }) => ({
            heading,
            variables: variables.filter(({ label, value }) => hasWords(search, [heading, label, value])),
        }))
        .filter(({ variables }) => variables.length > 0);

    return (
        <FlexPopover
            isOpen
            anchorRef={{ current: anchor }}
            position="bottom-end"
            width="300px"
            maxHeight="400px"
            onClose={onClose}
        >
            <PopoverSearch label="Search variables" value={search} onChange={setSearch} />
            {found.map(({ heading, variables: shown }) => (
                <PopoverGroup key={heading} heading={heading}>
                    {shown.map(({ key, label, value }) => (
                        <PopoverItem
                            key={key}
                            label={label}
                            detail={value.replaceAll('\n', ', ') || 'Not filled in'}
                            onClick={() => onChoose(key)}
                        />
                    ))}
                    {heading === variables[0].heading && (
                        <div className="px-2 py-1.5 text-[13px]">
                            <Link href={settingsURL}>Change these in the settings</Link>
                        </div>
                    )}
                </PopoverGroup>
            ))}
            {found.length === 0 && <p className="p-4 text-center text-[13px] text-neutral-500">No variables found.</p>}
        </FlexPopover>
    );
}
