import { useHttp } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { type Proposal } from '@/lib/assistant';

interface Props {
    proposal: Proposal;
    onChange: (proposal: Proposal) => void;
}

const titles = {
    pending: 'Add this transaction?',
    saving: 'Check your transactions before adding it again',
    saved: 'Saved to your books',
    cancelled: 'Cancelled, nothing was added',
    replaced: 'Replaced by a newer one',
    failed: 'Not added',
};

/** What the assistant wants to add, which is saved only with its button. */
export function ProposalCard({ proposal, onChange }: Props) {
    const http = useHttp<Record<string, never>, Proposal>({});
    const [failed, setFailed] = useState(false);

    async function decide(confirm: boolean) {
        const path = `/assistant/proposals/${proposal.id}`;
        setFailed(false);

        try {
            onChange(await (confirm ? http.post(`${path}/confirmation`) : http.delete(path)));
        } catch {
            setFailed(true);
        }
    }

    return (
        <div className="shrink-0 rounded-xl border border-neutral-200 p-3">
            <p
                className={`font-medium ${
                    proposal.status === 'saved'
                        ? 'text-emerald-700'
                        : proposal.status === 'failed'
                          ? 'text-red-700'
                          : 'text-black'
                }`}
            >
                {titles[proposal.status]}
            </p>
            <dl className="mt-2 grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5">
                {proposal.lines.map((line) => (
                    <div key={line.label} className="contents">
                        <dt className="text-neutral-500">{line.label}</dt>
                        <dd className="text-right break-words text-neutral-900">{line.value}</dd>
                    </div>
                ))}
            </dl>
            {proposal.error && <p className="mt-2 whitespace-pre-wrap text-red-700">{proposal.error}</p>}
            {failed && (
                <p role="alert" className="mt-2 text-red-700">
                    That didn&apos;t go through. Check your transactions before trying again.
                </p>
            )}
            {proposal.status === 'pending' && (
                <div className="mt-3 flex justify-end gap-2">
                    <Button disabled={http.processing} onClick={() => void decide(false)}>
                        Cancel
                    </Button>
                    <Button variant="primary" loading={http.processing} onClick={() => void decide(true)}>
                        Confirm
                    </Button>
                </div>
            )}
        </div>
    );
}
