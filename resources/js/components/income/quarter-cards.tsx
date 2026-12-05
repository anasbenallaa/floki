import { MetricCard, type ToneType, useBreakpoints } from '@xco-agency/corex-ui';

import { months } from '@/lib/expenses';

export interface QuarterCard {
    badge: { label: string; tone: ToneType };
    tooltip: string;
    value: string;
    /** The amounts of its months that have started. */
    sparkline: number[];
}

interface Props {
    /** From Q1 to Q4. */
    cards: QuarterCard[];
    selected: number;
    onSelect: (number: number) => void;
}

/** Chooses the quarter that a page shows. */
export function QuarterCards({ cards, selected, onSelect }: Props) {
    const { smDown } = useBreakpoints();

    return (
        <div role="group" aria-label="Quarter" className="metrics grid grid-cols-2 gap-2 @min-[53rem]:grid-cols-4">
            {cards.map(({ badge, tooltip, value, sparkline }, index) => {
                const number = index + 1;
                const isSelected = number === selected;

                return (
                    <div key={number} aria-current={isSelected || undefined}>
                        <MetricCard
                            title={smDown ? `Q${number}` : `Q${number} ${monthsOf(number)}`}
                            tooltip={tooltip}
                            badge={{ value: badge.label, tone: badge.tone }}
                            value={value}
                            sparklineData={smDown ? undefined : sparkline}
                            pressed={isSelected}
                            onClick={() => onSelect(number)}
                        />
                    </div>
                );
            })}
        </div>
    );
}

/** Writes the months of a quarter like Jan – Mar. */
function monthsOf(quarter: number) {
    return `${months[quarter * 3 - 3].slice(0, 3)} – ${months[quarter * 3 - 1].slice(0, 3)}`;
}
