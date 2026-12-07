import { Combobox } from '@xco-agency/corex-ui';

interface TagFieldProps {
    tags: string[];
    value: string;
    onChange: (tag: string) => void;
    error?: string;
    helpText?: string;
}

/** A tag to write, or one that others have, to choose from as it's written. */
export function TagField({
    tags,
    value,
    onChange,
    error,
    helpText = 'Buckets with the same tag are grouped together in Buckets.',
}: TagFieldProps) {
    const search = value.trim().toLowerCase();
    const found = tags.filter((tag) => tag !== value && tag.toLowerCase().includes(search));

    return (
        <Combobox
            items={found}
            filter={false}
            value={null}
            onValueChange={(tag: string | null) => tag && onChange(tag)}
            inputValue={value}
            onInputValueChange={onChange}
        >
            <Combobox.Input
                label="Tag (optional)"
                placeholder="Nexudev Staging"
                helpText={helpText}
                value={value}
                onChange={onChange}
                error={error}
                showChevron={found.length > 0}
            />
            <Combobox.Content maxHeight={256}>
                <Combobox.List aria-label="Tags">
                    {found.map((tag) => (
                        <Combobox.Item key={tag} value={tag}>
                            {tag}
                        </Combobox.Item>
                    ))}
                </Combobox.List>
            </Combobox.Content>
        </Combobox>
    );
}
