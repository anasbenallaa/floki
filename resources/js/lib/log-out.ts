import { router } from '@inertiajs/react';

export function logOut() {
    router.flushAll();
    router.post('/logout');
}
