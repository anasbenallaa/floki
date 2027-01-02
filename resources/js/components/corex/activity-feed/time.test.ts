import { describe, expect, it } from 'vitest';

import { activityDay, formatActivityDate, relativeActivityTime } from './time';

describe('activity times in Africa/Casablanca', () => {
    it('groups events by the calendar day in Casablanca', () => {
        const now = new Date('2027-01-02T00:30:00Z');

        expect(activityDay('2027-01-01T23:30:00Z', now)).toBe('Yesterday');
        expect(activityDay('2027-01-02T00:10:00Z', now)).toBe('Today');
        expect(activityDay('2026-12-30T12:00:00Z', now)).toBe('Earlier this week');
        expect(activityDay('2026-12-01T12:00:00Z', now)).toBe('Dec 1, 2026');
        expect(activityDay(null, now)).toBe('Unknown date');
    });

    it('formats absolute times with the Casablanca time zone', () => {
        const value = '2026-07-02T23:30:00Z';
        const expected = new Date(value).toLocaleString('en-US', {
            timeZone: 'Africa/Casablanca',
            dateStyle: 'medium',
            timeStyle: 'short',
        });

        expect(formatActivityDate(value)).toBe(expected);
        expect(formatActivityDate(value)).toContain('Jul');
    });

    it('writes relative times', () => {
        const now = new Date('2027-01-02T12:00:00Z');

        expect(relativeActivityTime('2027-01-02T11:59:30Z', now)).toBe('Just now');
        expect(relativeActivityTime('2027-01-02T11:59:00Z', now)).toBe('1 minute ago');
        expect(relativeActivityTime('2027-01-02T11:58:00Z', now)).toBe('2 minutes ago');
        expect(relativeActivityTime('2027-01-02T10:00:00Z', now)).toBe('2 hours ago');
        expect(relativeActivityTime('2027-01-02T12:00:05Z', now)).toBe('Just now');
    });
});
