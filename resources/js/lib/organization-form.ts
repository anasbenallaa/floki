import type { Page } from '@inertiajs/core';
import type { InertiaFormProps } from '@inertiajs/react';

import type { Organization } from '@/types';

/** The path of the saved image, a new file that replaces it, or nothing. */
export type ImageValue = string | File | null;

export interface OrganizationImages {
    logo: ImageValue;
    signature: ImageValue;
    /** Only the self-employed have a stamp. */
    stamp?: ImageValue;
}

const images = ['logo', 'signature', 'stamp'] as const;

/** Saves an organization, and sends its images only if they changed. */
export function saveOrganization<T extends OrganizationImages & Record<string, string | File | null>>(
    form: InertiaFormProps<T>,
    url: string,
) {
    form.transform((data) => {
        const values: Record<string, unknown> = { ...data };

        for (const image of images) {
            if (!(image in data)) continue;

            values[image] = data[image] instanceof File ? data[image] : null;
            values[`remove_${image}`] = data[image] === null;
        }

        return values as T;
    });

    form.patch(url, {
        preserveScroll: true,
        onSuccess: ({ props }: Page) => {
            const organization = props.organization as Organization;

            form.setData((data) => {
                const saved: Record<string, unknown> = { ...data };

                for (const image of images) {
                    if (image in data) saved[image] = organization[`${image}_path`];
                }

                return saved as T;
            });
        },
    });
}
