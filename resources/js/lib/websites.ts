/** Websites are saved without https://, which they're all assumed to have. */
export function websiteURL(website: string) {
    return website.includes('://') ? website : `https://${website}`;
}
