import { router } from '@inertiajs/react';

/** Opens Corex links with Inertia, so they don't reload the page. */
export function openLinksWithInertia() {
    document.addEventListener('shopify:navigate', (event) => {
        const href = (event.target as Element).getAttribute('href');

        if (href) {
            event.preventDefault();
            router.visit(href);
        }
    });
}
