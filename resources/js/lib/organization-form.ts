import type { Page } from '@inertiajs/core';
import type { InertiaFormProps } from '@inertiajs/react';

import type { Organization } from '@/types';

/** The path of the saved image, a new file that replaces it, or nothing. */
export type ImageValue = string | File | null;

export interface OrganizationImages {
    logo: ImageValue;
    signature: ImageValue;
}

/** Saves an organization, and sends its images only if they changed. */
export function saveOrganization<T extends OrganizationImages & Record<string, string | File | null>>(
    form: InertiaFormProps<T>,
    url: string,
) {
    form.transform(({ logo, signature, ...details }) => ({
        ...details,
        logo: logo instanceof File ? logo : null,
        remove_logo: logo === null,
        signature: signature instanceof File ? signature : null,
        remove_signature: signature === null,
    }));

    form.patch(url, {
        preserveScroll: true,
        onSuccess: ({ props }: Page) => {
            const { logo_path, signature_path } = props.organization as Organization;

            form.setData((data) => ({ ...data, logo: logo_path, signature: signature_path }));
        },
    });
}
