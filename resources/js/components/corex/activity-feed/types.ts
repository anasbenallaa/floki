import type { ReactNode } from 'react';
import type { IconType } from '@xco-agency/corex-ui';

export type ActivityDetailFieldType = {
    label: string;
    value: string;
};

export type ActivityActionType = {
    label: string;
    variant?: 'primary' | 'secondary' | 'tertiary';
    onClick?: () => void;
};

export type ActivityEventType = string;
export type ActivityFilterOption = { label: string; value: ActivityEventType };

export type ActivityItemType = {
    id: string;
    title: string;
    badgeText: string;
    badgeTone?: 'info' | 'success' | 'warning' | 'critical' | 'neutral';
    timestamp: string;
    dateGroup: string;
    dateTime?: { value: string; label: string };
    description: string;
    icon: IconType;
    iconTone?: 'info' | 'success' | 'warning' | 'critical' | 'neutral';
    details?: ActivityDetailFieldType[];
    actions?: ActivityActionType[];
    eventType: ActivityEventType;
    payload?: Record<string, unknown>;
};

export type ActivityFiltersType = {
    eventType: ActivityEventType;
};

export type ActivityFiltersPropsType = {
    title?: string;
    titleId?: string;
    options?: ActivityFilterOption[];
    headerActions?: ReactNode;
    activeFilter: ActivityEventType;
    onSelectFilter: (eventType: ActivityEventType) => void;
    onRefresh: () => void;
    isRefreshing?: boolean;
};

export type ActivityTimelineItemPropsType = {
    item: ActivityItemType;
    isLast?: boolean;
    onActionClick?: (actionLabel: string, item: ActivityItemType) => void;
    onViewPayload?: (item: ActivityItemType) => void;
};

export type ActivityPayloadModalPropsType = {
    open: boolean;
    item: ActivityItemType | null;
    onClose: () => void;
};

export type ActivityEmptyStatePropsType = {
    onReset?: () => void;
    message?: string;
};
