import { useHttp } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { type Proposal } from '@/lib/assistant';

interface Props {
    proposal: Proposal;
    onChange: (proposal: Proposal) => void;
}

const titles = {
    pending: 'Waiting for confirmation',
    saving: 'Check before confirming it again',
    saved: 'Saved',
    cancelled: 'Cancelled, nothing was changed',
    replaced: 'Replaced by a newer one',
    failed: 'Not saved',
};

const remoteTitles = {
    ...titles,
    saving: 'Check the server before trying again',
    saved: 'Done',
    cancelled: 'Cancelled',
    failed: 'Failed',
};

/** What the assistant wants to change, which happens only with its button. */
export function ProposalCard({ proposal, onChange }: Props) {
    const http = useHttp<Record<string, never>, Proposal>({});
    const [failed, setFailed] = useState(false);
    const remote = proposal.tool === 'mcp_call' || proposal.lines.some((line) => line.label === 'MCP server');
    const title = (remote ? remoteTitles : titles)[proposal.status];

    async function decide(confirm: boolean) {
        const path = '/assistant/proposals/' + proposal.id;
        setFailed(false);

        try {
            onChange(await (confirm ? http.post(path + '/confirmation') : http.delete(path)));
        } catch {
            setFailed(true);
        }
    }

    const statusColor =
        proposal.status === 'saved'
            ? 'bg-emerald-50 text-emerald-700'
            : proposal.status === 'failed'
              ? 'bg-red-50 text-red-700'
              : proposal.status === 'pending'
                ? 'bg-amber-50 text-amber-800'
                : 'bg-neutral-100 text-neutral-600';

    return (
        <div className="w-full shrink-0 rounded-2xl border border-neutral-200 bg-white px-4 py-3.5 text-sm">
            <div className="flex flex-wrap items-center justify-between gap-2">
                {remote ? (
                    <>
                        <span className="font-medium text-neutral-900">
                            {proposal.lines.find((line) => line.label === 'Tool')?.value ?? 'MCP action'}
                        </span>
                        <span className={'rounded-full px-2.5 py-0.5 text-xs font-medium ' + statusColor}>{title}</span>
                    </>
                ) : (
                    <p
                        className={
                            'font-medium ' +
                            (proposal.status === 'saved'
                                ? 'text-emerald-700'
                                : proposal.status === 'failed'
                                  ? 'text-red-700'
                                  : 'text-black')
                        }
                    >
                        {title}
                    </p>
                )}
            </div>
            <dl
                className={
                    'mt-2.5 grid gap-x-4 gap-y-1.5 ' +
                    (remote ? 'grid-cols-[auto_minmax(0,1fr)]' : 'grid-cols-[auto_minmax(0,1fr)]')
                }
            >
                {proposal.lines.map((line) => (
                    <div key={line.label} className="contents">
                        <dt className="text-neutral-500">
                            {remote && line.label === 'MCP server' ? 'Server' : line.label}
                        </dt>
                        <dd
                            className={
                                'min-w-0 break-words text-neutral-900 [overflow-wrap:anywhere] ' +
                                (remote ? 'text-left' : 'text-right') +
                                (remote && line.label === 'Arguments' ? ' font-mono text-xs leading-5' : '')
                            }
                        >
                            {line.value}
                        </dd>
                    </div>
                ))}
            </dl>
            {proposal.error && <p className="mt-2 whitespace-pre-wrap text-red-700">{proposal.error}</p>}
            {failed && (
                <p role="alert" className="mt-2 text-red-700">
                    {remote
                        ? "That didn't go through. Check the server before trying again."
                        : "That didn't go through. Check your transactions before trying again."}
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
