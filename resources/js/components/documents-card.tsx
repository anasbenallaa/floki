import { Button, Card, EmptyState, InlineStack, Link, Table, Text } from '@xco-agency/corex-ui';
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
                    <Table variant="list">
                        <Table.HeaderRow>
                            <Table.HeaderCell listSlot="primary">Title</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Type</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Year</Table.HeaderCell>
                            <Table.HeaderCell listSlot="inline">
                                <Text accessibilityVisibility="exclusive">Actions</Text>
                            </Table.HeaderCell>
                        </Table.HeaderRow>
                        <Table.Body>
                            {documents.map((document) => (
                                <Table.Row key={document.id}>
                                    <Table.Cell>
                                        <Link href={`${path}/documents/${document.id}`} target="_blank">
                                            {document.title}
                                        </Link>
                                    </Table.Cell>
                                    <Table.Cell>{types.find((type) => type.value === document.type)?.label}</Table.Cell>
                                    <Table.Cell>{document.year ?? 'None'}</Table.Cell>
                                    <Table.Cell>
                                        <Button
                                            variant="tertiary"
                                            tone="critical"
                                            icon="delete"
                                            accessibilityLabel={`Delete ${document.title}`}
                                            onClick={() => setDeleting(document)}
                                        />
                                    </Table.Cell>
                                </Table.Row>
                            ))}
                        </Table.Body>
                    </Table>
                    <InlineStack>{addButton}</InlineStack>
                </>
            )}
            <AddDocument path={path} types={types} open={adding} onClose={() => setAdding(false)} />
            <DeleteDocument path={path} document={deleting} onClose={() => setDeleting(undefined)} />
        </Card>
    );
}
