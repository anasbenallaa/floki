import { Button, Tooltip } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

interface Props {
    /** What is copied, such as "password". */
    name: string;
    value: string;
    /** Takes the place of the accessory of a field, which shows it as a suffix inside. */
    slot?: 'accessory';
}

/** Copies a value, which the check mark confirms for a moment. */
export function CopyButton({ name, value, slot }: Props) {
    const [copied, setCopied] = useState(false);

    useEffect(() => {
        if (!copied) return;

        const timer = setTimeout(() => setCopied(false), 2000);

        return () => clearTimeout(timer);
    }, [copied]);

    async function copy() {
        await navigator.clipboard.writeText(value);
        setCopied(true);
    }

    return (
        <Tooltip content={copied ? 'Copied' : `Copy ${name}`}>
            <Button
                slot={slot}
                variant="tertiary"
                icon={copied ? 'check' : 'clipboard'}
                accessibilityLabel={copied ? `Copied ${name}` : `Copy ${name}`}
                disabled={value === ''}
                onClick={copy}
            />
        </Tooltip>
    );
}
