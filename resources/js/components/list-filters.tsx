import { router } from '@inertiajs/react';
import { Button, type IndexFilterItemType, IndexFilters, Tabs } from '@xco-agency/corex-ui';
import { type ComponentProps, useState } from 'react';

import type { ListColumn, ListFilter, ListSort, ListView } from '@/lib/lists';

const operators = [
    { value: 'is', label: 'Is' },
    { value: 'is_not', label: 'Is not' },
] satisfies { value: ListFilter['operator']; label: string }[];

interface Props<Tab extends string, Filter extends string, Column extends string> {
    /** What's in the list, like "clients". The page has them under the same name. */
    name: string;
    tabs: { id: Tab; label: string }[];
    filters: (Pick<IndexFilterItemType, 'label' | 'options'> & { key: Filter })[];
    toggles?: ComponentProps<typeof IndexFilters.ViewOptionsToggles>['items'];
    view: ListView<Tab, Filter>;
    onViewChange: (changes: Partial<ListView<Tab, Filter>>) => void;
    sort: ListSort<Column>;
    onSort: (sort: ListSort<Column>) => void;
    columns: ListColumn<Column>[];
    onColumnsChange: (columns: ListColumn<Column>[]) => void;
}

/** What's above a list: tabs, a search, filters, and the choice of its order and columns. */
export function ListFilters<Tab extends string, Filter extends string, Column extends string>({
    name,
    tabs,
    filters,
    toggles,
    view,
    onViewChange,
    sort,
    onSort,
    columns,
    onColumnsChange,
}: Props<Tab, Filter, Column>) {
    const applied = view.filters;

    const change = (key: string, values: Partial<ListFilter<Filter>>) =>
        onViewChange({ filters: applied.map((filter) => (filter.key === key ? { ...filter, ...values } : filter)) });

    const remove = (key: string) => onViewChange({ filters: applied.filter((filter) => filter.key !== key) });

    const add = (key: string, position: number) =>
        onViewChange({ filters: applied.toSpliced(position, 0, { key: key as Filter, operator: 'is', values: [] }) });

    function choose(key: string, value: string | string[]) {
        const values = [value].flat();

        if (values.length === 0) {
            remove(key);
        } else {
            change(key, { values });
        }
    }

    function sortBy(key: string) {
        const column = columns.find((column) => column.key === key)!;

        onSort({ key: column.key, direction: column.sort! });
    }

    return (
        <IndexFilters saveAction={false}>
            <IndexFilters.SearchField
                tabs={<Tabs compact tabs={tabs} value={view.tab} onChange={(tab) => onViewChange({ tab })} />}
                queryValue={view.search}
                queryPlaceholder={`Search ${name}`}
                onQueryChange={(search) => onViewChange({ search })}
                onQueryClear={() => onViewChange({ search: '' })}
                debounceDelay={0}
                filters={filters.map((filter) => ({ ...filter, operators }))}
                appliedFilters={applied.map(({ key, operator, values }) => ({
                    key,
                    operator,
                    value: values,
                    onRemove: remove,
                }))}
                onAddFilter={add}
                onFilterSelect={choose}
                onOperatorChange={(key, operator) => change(key, { operator: operator as ListFilter['operator'] })}
                onClearAll={() => onViewChange({ search: '', filters: [] })}
            />
            <IndexFilters.Actions>
                <IndexFilters.ViewOptions>
                    <IndexFilters.ViewOptionsSort
                        options={columns
                            .filter(({ sort }) => sort)
                            .map(({ key, label }) => ({ value: key, label: String(label) }))}
                        value={sort.key}
                        onChange={sortBy}
                    />
                    {toggles && <IndexFilters.ViewOptionsToggles items={toggles} />}
                    <IndexFilters.ViewOptionsColumns columns={columns} onChange={onColumnsChange} />
                </IndexFilters.ViewOptions>
                <RefreshButton name={name} />
            </IndexFilters.Actions>
        </IndexFilters>
    );
}

function RefreshButton({ name }: { name: string }) {
    const [refreshing, setRefreshing] = useState(false);

    function refresh() {
        router.reload({
            only: [name],
            onStart: () => setRefreshing(true),
            onFinish: () => setRefreshing(false),
        });
    }

    return (
        <Button
            variant="tertiary"
            icon="refresh"
            accessibilityLabel={`Refresh ${name}`}
            loading={refreshing}
            onClick={refresh}
        />
    );
}
