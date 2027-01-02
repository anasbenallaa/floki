import { EmptyState, Text } from '@xco-agency/corex-ui';
import type { ActivityEmptyStatePropsType } from '../types';

export function ActivityEmptyState({ onReset, message }: ActivityEmptyStatePropsType) {
    return (
        <EmptyState
            heading={onReset ? 'No activity found' : 'No activity yet'}
            action={
                onReset
                    ? {
                          content: 'Reset filter',
                          onAction: onReset,
                          variant: 'secondary',
                      }
                    : undefined
            }
            padding="base"
        >
            <Text as="p" tone="neutral" variant="small">
                {message ??
                    'There are no activity events matching the selected filter. Try selecting "All activities" or refreshing.'}
            </Text>
        </EmptyState>
    );
}
