import { Icon } from '@xco-agency/corex-ui';

import { type AccountType, type Provider, providers } from '@/lib/accounts';

interface Props {
    provider: Provider | null;
    type: AccountType;
    compact?: boolean;
}

/** The logo of the provider, or an icon for the type without one. */
export function AccountLogo({ provider, type, compact = false }: Props) {
    return (
        <span
            className={`flex shrink-0 items-center justify-center overflow-hidden rounded-full border border-neutral-200 bg-white ${compact ? 'size-7' : 'size-9'}`}
        >
            {provider ? (
                <img src={providers[provider].logo} alt="" className="size-full" />
            ) : (
                <Icon source={type === 'bank' ? 'bank' : 'credit-card'} color="subdued" />
            )}
        </span>
    );
}
