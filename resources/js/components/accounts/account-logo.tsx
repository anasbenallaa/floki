import { Icon } from '@xco-agency/corex-ui';

import { type AccountType, type Provider, providers } from '@/lib/accounts';

interface Props {
    provider: Provider | null;
    type: AccountType;
}

/** The logo of the provider, or an icon for the type without one. */
export function AccountLogo({ provider, type }: Props) {
    return (
        <span className="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-full border border-neutral-200 bg-white">
            {provider ? (
                <img src={providers[provider].logo} alt="" className="size-full" />
            ) : (
                <Icon source={type === 'bank' ? 'bank' : 'credit-card'} color="subdued" />
            )}
        </span>
    );
}
