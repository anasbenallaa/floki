/** The user's current day, like 2026-03-10. */
export function today() {
    const now = new Date();
    const pad = (part: number) => String(part).padStart(2, '0');

    return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

/** Writes a date like Mar 10, 2026. */
export function formatDate(date: string) {
    return new Date(`${date}T00:00`).toLocaleDateString('en-US', { dateStyle: 'medium' });
}
