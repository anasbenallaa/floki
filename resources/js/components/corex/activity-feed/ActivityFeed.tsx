import { router } from '@inertiajs/react';
import { Banner, BlockStack, Button, Card, InlineStack, Text } from '@xco-agency/corex-ui';
import * as React from 'react';

import { ActivityEmptyState } from './partials/ActivityEmptyState';
import { ActivityFilters } from './partials/ActivityFilters';
import { ActivityPayloadModal } from './partials/ActivityPayloadModal';
import { ActivityTimelineItem } from './partials/ActivityTimelineItem';
import { activityDay, formatActivityDate, relativeActivityTime } from './time';
import type { ActivityEventType, ActivityFilterOption, ActivityItemType } from './types';

export interface ActivityEvent extends Omit<ActivityItemType, 'timestamp' | 'dateGroup' | 'dateTime' | 'eventType'> {
    at: string | null;
    /** The filter this event belongs to, shown as its label. Defaults to the badge. */
    filter?: string;
}

interface Props {
    title: string;
    titleId?: string;
    description?: React.ReactNode;
    events: ActivityEvent[];
    /** Page properties to reload. */
    refreshOnly?: string[];
    onRefresh?: () => void | Promise<unknown>;
    emptyMessage?: string;
    before?: React.ReactNode;
    children?: React.ReactNode;
    headerActions?: React.ReactNode;
    embedded?: boolean;
    limit?: number;
    /** For filters that the server applies, across all pages of a log. */
    serverFilter?: {
        value: string;
        options: ActivityFilterOption[];
        onChange: (value: string) => void;
    };
}

export function ActivityFeed({
    title,
    titleId,
    description,
    events,
    refreshOnly,
    onRefresh,
    emptyMessage = 'No activity recorded yet.',
    before,
    children,
    headerActions,
    embedded = false,
    limit,
    serverFilter,
}: Props) {
    const [localFilter, setLocalFilter] = React.useState<ActivityEventType>('all');
    const [isRefreshing, setIsRefreshing] = React.useState(false);
    const [refreshFailed, setRefreshFailed] = React.useState(false);
    const [inspectedItem, setInspectedItem] = React.useState<ActivityItemType | null>(null);
    const [now, setNow] = React.useState(() => new Date());
    const [visible, setVisible] = React.useState(limit ?? Infinity);

    React.useEffect(() => {
        const timer = setInterval(() => setNow(new Date()), 30000);

        return () => clearInterval(timer);
    }, []);

    const sorted = events.toSorted((a, b) => time(b.at) - time(a.at));
    const activeFilter = serverFilter?.value ?? localFilter;

    const options: ActivityFilterOption[] = serverFilter
        ? serverFilter.options
        : [
              { label: 'All activities', value: 'all' },
              ...[...new Set(sorted.map((event) => event.filter ?? event.badgeText))].map((label) => ({
                  label,
                  value: filterValue(label),
              })),
          ];

    // Keep a selected filter available even if a refresh removed its last event...
    if (!serverFilter && activeFilter !== 'all' && !options.some((option) => option.value === activeFilter)) {
        options.push({ label: activeFilter.slice('filter:'.length), value: activeFilter });
    }

    const filtered = serverFilter
        ? sorted
        : sorted.filter(
              (event) => activeFilter === 'all' || filterValue(event.filter ?? event.badgeText) === activeFilter,
          );

    const groups = new Map<string, ActivityItemType[]>();
    for (const { at, filter, ...event } of filtered.slice(0, visible)) {
        const item: ActivityItemType = {
            ...event,
            iconTone: event.iconTone ?? (event.badgeTone === 'neutral' ? undefined : event.badgeTone),
            eventType: filter ?? event.badgeText,
            timestamp: relativeActivityTime(at, now),
            dateTime: at ? { value: at, label: `${formatActivityDate(at)} (Casablanca)` } : undefined,
            dateGroup: activityDay(at, now),
        };
        const group = groups.get(item.dateGroup);
        if (group) group.push(item);
        else groups.set(item.dateGroup, [item]);
    }

    function selectFilter(value: string) {
        if (serverFilter) serverFilter.onChange(value);
        else setLocalFilter(value);
        setVisible(limit ?? Infinity);
    }

    function handleRefresh() {
        setNow(new Date());
        setRefreshFailed(false);

        if (onRefresh) {
            setIsRefreshing(true);
            void Promise.resolve()
                .then(onRefresh)
                .catch(() => setRefreshFailed(true))
                .finally(() => setIsRefreshing(false));
            return;
        }

        router.reload({
            ...(refreshOnly ? { only: refreshOnly } : {}),
            onStart: () => setIsRefreshing(true),
            onFinish: () => setIsRefreshing(false),
            onNetworkError: () => {
                setRefreshFailed(true);
                return false;
            },
            onHttpException: () => {
                setRefreshFailed(true);
                return false;
            },
        });
    }

    const content = (
        <BlockStack gap="base">
            <div>
                <ActivityFilters
                    title={title}
                    titleId={titleId}
                    options={options}
                    activeFilter={activeFilter}
                    onSelectFilter={selectFilter}
                    onRefresh={handleRefresh}
                    isRefreshing={isRefreshing}
                    headerActions={headerActions}
                />
                {description && <Text color="subdued">{description}</Text>}
            </div>

            {before}

            {refreshFailed && (
                <Banner dismissible onDismiss={() => setRefreshFailed(false)} tone="critical">
                    Couldn't refresh the activity. Try again.
                </Banner>
            )}

            {filtered.length === 0 ? (
                <ActivityEmptyState
                    message={
                        serverFilter && activeFilter !== 'all'
                            ? undefined
                            : events.length === 0
                              ? emptyMessage
                              : undefined
                    }
                    onReset={activeFilter !== 'all' ? () => selectFilter('all') : undefined}
                />
            ) : (
                <div className="min-w-0 [overflow-wrap:anywhere]">
                    <BlockStack gap="large-100">
                        {[...groups].map(([dateGroup, items]) => (
                            <div key={dateGroup}>
                                <InlineStack paddingBlockEnd="small">
                                    <Text variant="base" heading>
                                        {dateGroup}
                                    </Text>
                                </InlineStack>

                                {items.map((item, index) => (
                                    <ActivityTimelineItem
                                        key={item.id}
                                        item={item}
                                        isLast={index === items.length - 1}
                                        onViewPayload={setInspectedItem}
                                    />
                                ))}
                            </div>
                        ))}
                    </BlockStack>
                </div>
            )}

            {filtered.length > visible && (
                <InlineStack justifyContent="center">
                    <Button variant="secondary" onClick={() => setVisible((count) => count + (limit ?? 10))}>
                        Show more ({filtered.length - visible})
                    </Button>
                </InlineStack>
            )}

            {children}

            {inspectedItem && <ActivityPayloadModal open item={inspectedItem} onClose={() => setInspectedItem(null)} />}
        </BlockStack>
    );

    return (
        <section aria-label={titleId ? undefined : title} aria-labelledby={titleId}>
            {embedded ? content : <Card>{content}</Card>}
        </section>
    );
}

function filterValue(label: string) {
    return `filter:${label}`;
}

function time(value: string | null) {
    const parsed = value ? new Date(value).getTime() : NaN;

    return Number.isNaN(parsed) ? 0 : parsed;
}

/** Key and value rows, like those of the corex-ui activity feed. */
export function activityDetails(rows: [string, string | number | null | undefined | false][]) {
    return rows
        .filter((row) => row[1] !== null && row[1] !== undefined && row[1] !== false && row[1] !== '')
        .map(([label, value]) => ({ label: `${label}:`, value: String(value) }));
}
