import { Button } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

interface Props {
    /** What is copied, such as "password". */
    name: string;
    value: string;
}

export function CopyButton({ name, value }: Props) {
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
        <Button
            icon={copied ? 'check' : 'clipboard'}
            accessibilityLabel={copied ? `Copied ${name}` : `Copy ${name}`}
            disabled={value === ''}
            onClick={copy}
        >
            {copied ? 'Copied' : 'Copy'}
        </Button>
    );
}
