import type { VisitOptions } from '@inertiajs/core';

/** Fades into the next page. Whatever changes on the same page, like a filter, shows at once. */
export function fadeBetweenPages(href: string, { method = 'get' }: VisitOptions): VisitOptions {
    const isNextPage = method === 'get' && new URL(href, location.href).pathname !== location.pathname;
    // It fades out itself, and the page would cover it...
    const isSearching = document.querySelector('[data-slot="command-dialog-overlay"]') !== null;

    return { viewTransition: isNextPage && !isSearching };
}
