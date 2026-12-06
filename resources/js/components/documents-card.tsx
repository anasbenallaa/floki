import { Button, Card, EmptyState, Icon, InlineStack, Link } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddDocument } from '@/components/add-document';
import { DeleteDocument } from '@/components/delete-document';

export interface Document {
    id: number;
    type: string;
    title: string;
    year: number | null;
}

export interface DocumentType {
    value: string;
    label: string;
}

interface Props {
    documents: Document[];
    types: DocumentType[];
    /** The settings page that holds the documents, like /settings/llc. */
    path?: string;
    tooltip?: string;
}

export function DocumentsCard({
    documents,
    types,
    path = '/settings/llc',
    tooltip = 'Articles of Organization, EIN letter, filed 5472s and annual reports.',
}: Props) {
    const [adding, setAdding] = useState(false);
    const [deleting, setDeleting] = useState<Document>();

    const addButton = <Button onClick={() => setAdding(true)}>Add document</Button>;

    return (
        <Card heading="Documents" tooltip={tooltip}>
            {documents.length === 0 ? (
                <EmptyState heading="No documents yet" action={addButton}>
                    Keep your company's papers here, where only you can open them.
                </EmptyState>
            ) : (
                <>
                    <ul className="divide-y divide-neutral-200 rounded-xl border border-neutral-200 text-[13px] leading-5">
                        {documents.map((document) => (
                            <DocumentRow
                                key={document.id}
                                document={document}
                                type={types.find((type) => type.value === document.type)?.label}
                                href={`${path}/documents/${document.id}`}
                                onDelete={() => setDeleting(document)}
                            />
                        ))}
                    </ul>
                    <InlineStack>{addButton}</InlineStack>
                </>
            )}
            <AddDocument path={path} types={types} open={adding} onClose={() => setAdding(false)} />
            <DeleteDocument path={path} document={deleting} onClose={() => setDeleting(undefined)} />
        </Card>
    );
}

interface RowProps {
    document: Document;
    type?: string;
    href: string;
    onDelete: () => void;
}

function DocumentRow({ document, type, href, onDelete }: RowProps) {
    // Without a title of its own, the type is the title already...
    const details = [type !== document.title && type, document.year].filter(Boolean).join(' · ');

    return (
        <li className="flex items-center gap-3 p-3">
            <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-neutral-100 text-neutral-500">
                <Icon source="file" />
            </span>
            <div className="min-w-0 flex-1">
                <p className="truncate font-medium">
                    <Link href={href} target="_blank">
                        {document.title}
                    </Link>
                </p>
                {details && <p className="text-neutral-500">{details}</p>}
            </div>
            <Button
                variant="tertiary"
                tone="critical"
                icon="delete"
                accessibilityLabel={`Delete ${document.title}`}
                onClick={onDelete}
            />
        </li>
    );
}
