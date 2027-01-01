/** The lists of the vault, one for each kind of secret that it keeps. The sidebar opens a second panel to show them. */
export const loginsView = { label: 'Logins', href: '/vault', icon: 'lock' as const };
export const storageKeysView = { label: 'Storage keys', href: '/vault/storage-keys', icon: 'database' as const };
export const emailAccountsView = { label: 'Email', href: '/vault/email-accounts', icon: 'email' as const };
export const cloudflareTokensView = { label: 'Cloudflare', href: '/vault/cloudflare-tokens', icon: 'globe' as const };
export const serversView = { label: 'Servers', href: '/vault/servers', icon: 'code' as const };
