import { EmptyState } from '@xco-agency/corex-ui';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <main className="flex min-h-svh flex-col justify-center">
            <EmptyState heading={String(error.status)} action={{ content: 'Go home', url: '/' }}>
                {error.message}
            </EmptyState>
        </main>
    );
}
