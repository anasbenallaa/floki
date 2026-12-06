import { Button, Card, EmptyState } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { CardGrid } from '@/components/dashboard/card-grid';
import {
    CashFlowCard,
    ClientsCard,
    ExpensesCard,
    IncomeCard,
    LLCCard,
    SpendingCard,
    ThisYearStats,
} from '@/components/dashboard/money-cards';
import { UptimeCard } from '@/components/dashboard/uptime-card';
import { VaultCard } from '@/components/dashboard/vault-card';
import { Page } from '@/components/page';
import { type CardID, cardNames, type DashboardCard, type DashboardData, resetCards, saveCards } from '@/lib/dashboard';

interface Props extends DashboardData {
    cards: DashboardCard[];
    uptimeConnected: boolean;
}

export default function Dashboard({ cards: savedCards, uptimeConnected, ...data }: Props) {
    // The page keeps its cards, so a change shows right away while it's saved...
    const [cards, setCards] = useState(savedCards);
    const [isArranging, setArranging] = useState(false);
    const hidden = cards.filter((card) => card.hidden);

    function change(changed: DashboardCard[]) {
        setCards(changed);
        saveCards(changed, data);
    }

    function show(id: CardID) {
        change(cards.map((card) => (card.id === id ? { ...card, hidden: false } : card)));
    }

    const stats = <ThisYearStats income={data.income} expenses={data.expenses} ledger={data.ledger} />;

    return (
        <Page
            heading="Home"
            center={<div className="py-3 max-xl:hidden">{stats}</div>}
            inlineSize="large"
            primaryAction={isArranging ? { label: 'Done', onClick: () => setArranging(false) } : undefined}
            secondaryActions={
                isArranging
                    ? [{ label: 'Reset', icon: 'reset', onClick: () => resetCards(setCards) }]
                    : [{ label: 'Arrange', icon: 'drag-drop', onClick: () => setArranging(true) }]
            }
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-4 max-md:pt-2 md:pr-3">
                {/* The header has room for the numbers on wide screens only... */}
                <div className="@container xl:hidden">
                    <div className="flex justify-center">
                        <div className="@max-4xl:w-full">{stats}</div>
                    </div>
                </div>
                {isArranging && <HiddenCards cards={hidden} onShow={show} />}
                {hidden.length === cards.length && !isArranging ? (
                    <Card>
                        <EmptyState
                            heading="Every card is hidden"
                            action={{ content: 'Arrange cards', onAction: () => setArranging(true) }}
                        >
                            Show the cards you want to see here again.
                        </EmptyState>
                    </Card>
                ) : (
                    <CardGrid cards={cards} isArranging={isArranging} onChange={change}>
                        {({ id, size }) => {
                            switch (id) {
                                case 'income':
                                    return <IncomeCard income={data.income} />;
                                case 'clients':
                                    return <ClientsCard income={data.income} />;
                                case 'cashflow':
                                    return <CashFlowCard income={data.income} expenses={data.expenses} />;
                                case 'expenses':
                                    return <ExpensesCard expenses={data.expenses} />;
                                case 'spending':
                                    return <SpendingCard expenses={data.expenses} />;
                                case 'llc':
                                    return <LLCCard ledger={data.ledger} />;
                                case 'uptime':
                                    return <UptimeCard isConnected={uptimeConnected} uptime={data.uptime} />;
                                case 'vault':
                                    return <VaultCard logins={data.logins} size={size} />;
                            }
                        }}
                    </CardGrid>
                )}
            </div>
        </Page>
    );
}

function HiddenCards({ cards, onShow }: { cards: DashboardCard[]; onShow: (id: CardID) => void }) {
    return (
        <div className="flex flex-wrap items-center gap-2 rounded-xl border border-dashed border-neutral-300 px-4 py-3 text-[13px] leading-5 text-neutral-600">
            <p className="mr-auto">
                Drag the cards to move them, and use their buttons to resize or hide them.
                {cards.length > 0 && ' Hidden cards come back where they were.'}
            </p>
            {cards.map(({ id }) => (
                <Button key={id} icon="view" onClick={() => onShow(id)}>
                    {`Show ${cardNames[id].label}`}
                </Button>
            ))}
        </div>
    );
}
