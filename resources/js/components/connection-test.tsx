import { useHttp } from '@inertiajs/react';
import { Button, Icon } from '@xco-agency/corex-ui';
import { useState } from 'react';

interface Connection {
    connected: boolean;
    message: string;
}

interface Props {
    /** Where the credentials are tried. */
    url: string;
    credentials: Record<string, unknown>;
    /** In a card's header, the result comes before the button, which stays at the end. */
    inHeader?: boolean;
}

/** Tries credentials as they're written, before they're saved. */
export function ConnectionTest({ url, credentials, inHeader = false }: Props) {
    const http = useHttp<Record<string, never>, Connection>({});
    const [tested, setTested] = useState<{ keys: string; result: Connection }>();
    const keys = JSON.stringify(credentials);
    // A result is about the credentials it tried, not ones written since...
    const result = tested?.keys === keys ? tested.result : undefined;

    async function test() {
        http.transform(() => JSON.parse(keys));
        try {
            setTested({ keys, result: await http.post(url) });
        } catch {
            const message = Object.values(http.errors)[0] ?? "The connection couldn't be tested. Try again.";
            setTested({ keys, result: { connected: false, message } });
        }
    }

    return (
        <div className={`flex flex-wrap items-center gap-x-3 gap-y-2 ${inHeader ? 'flex-row-reverse' : ''}`}>
            <Button loading={http.processing} onClick={test}>
                Test connection
            </Button>
            {result && (
                <p
                    aria-live="polite"
                    className={`flex items-center gap-1.5 text-[13px] leading-5 ${result.connected ? 'text-green-700' : 'text-red-800'}`}
                >
                    <Icon source={result.connected ? 'check-circle' : 'alert-circle'} />
                    {result.message}
                </p>
            )}
        </div>
    );
}
