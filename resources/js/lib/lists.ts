import type { IndexFilterColumnItemType, IndexTableHeadingType, IndexTablePropsType } from '@xco-agency/corex-ui';

import { useSaved } from '@/lib/use-saved';

export interface ListFilter<Key extends string = string> {
    key: Key;
    operator: 'is' | 'is_not';
    /** A new filter has none, and finds everything until it does. */
    values: string[];
}

/** What a list shows. */
export interface ListView<Tab extends string, Filter extends string> {
    tab: Tab;
    search: string;
    filters: ListFilter<Filter>[];
}

/** Whether something with these values is what the filters look for. */
export function passes<Filter extends string>(filters: ListFilter<Filter>[], values: Record<Filter, string>) {
    return filters.every(
        (filter) =>
            filter.values.length === 0 || filter.values.includes(values[filter.key]) === (filter.operator === 'is'),
    );
}

type Direction = 'ascending' | 'descending';

export interface ListSort<Key extends string> {
    key: Key;
    direction: Direction;
}

export interface ListColumn<Key extends string> extends IndexFilterColumnItemType {
    key: Key;
    visible: boolean;
    minWidth: number;
    /** For the CSS grid. Otherwise, the column is as wide as its content, or takes the rest as the last one. */
    width?: string;
    format?: 'currency';
    /** The direction that the column is first sorted in, if it can be. */
    sort?: Direction;
}

/** How to compare two things by each of the columns that can be sorted. */
export type Comparisons<Key extends string, T> = Partial<Record<Key, (a: T, b: T) => number>>;

export function sortList<Key extends string, T>(
    items: T[],
    { key, direction }: ListSort<Key>,
    comparisons: Comparisons<Key, T>,
) {
    const compare = comparisons[key] ?? (() => 0);

    return items.toSorted((a, b) => (direction === 'ascending' ? compare(a, b) : compare(b, a)));
}

type SavedColumn<Key extends string> = Pick<ListColumn<Key>, 'key' | 'visible'>;

/** The columns as the user left them. Ones that didn't exist yet come last. */
export function useColumns<Key extends string>(name: string, all: ListColumn<Key>[]) {
    const [saved, setSaved] = useSaved<SavedColumn<Key>[]>(name, []);

    const known = saved.flatMap(({ key, visible }) =>
        all.filter((column) => column.key === key).map((column) => ({ ...column, visible })),
    );
    const columns = [...known, ...all.filter(({ key }) => !saved.some((column) => column.key === key))];

    const save = (columns: ListColumn<Key>[]) => setSaved(columns.map(({ key, visible }) => ({ key, visible })));

    return [columns, save] as const;
}

/** The part of a table that's about its columns. */
export function tableColumns<Key extends string>(
    columns: ListColumn<Key>[],
    sort: ListSort<Key>,
    onSort: (sort: ListSort<Key>) => void,
): Pick<IndexTablePropsType, 'sortColumnIndex' | 'sortDirection' | 'onSort'> & { headings: IndexTableHeadingType[] } {
    return {
        headings: columns.map(({ key, label, minWidth, width, format, sort }) => ({
            id: key,
            title: label,
            minWidth,
            width,
            format,
            sortable: sort !== undefined,
            defaultSortDirection: sort,
        })),
        sortColumnIndex: columns.findIndex(({ key }) => key === sort.key),
        sortDirection: sort.direction,
        onSort: (index, direction) => onSort({ key: columns[index].key, direction }),
    };
}
