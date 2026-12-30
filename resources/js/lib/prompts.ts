import type { PromptBody, PromptSummary } from '@/types';

export function promptUrl(prompt: Pick<PromptSummary, 'id' | 'slug'>): string {
    return `/p/${prompt.id}/${prompt.slug}`;
}

export async function fetchPromptBody(id: number): Promise<string> {
    const response = await fetch(`/api/prompts/${id}/body`, { headers: { Accept: 'application/json' } });
    if (!response.ok) {
        throw new Error(`Couldn't load prompt ${id}: ${response.status}`);
    }
    const { body } = (await response.json()) as PromptBody;
    return body;
}

const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ['year', 365 * 24 * 3600],
    ['month', 30 * 24 * 3600],
    ['day', 24 * 3600],
    ['hour', 3600],
    ['minute', 60],
];

const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });

// "3 hours ago", like HN.
export function timeAgo(iso: string, now: Date = new Date()): string {
    const seconds = Math.round((now.getTime() - new Date(iso).getTime()) / 1000);
    for (const [unit, size] of units) {
        if (seconds >= size) {
            return relative.format(-Math.floor(seconds / size), unit);
        }
    }
    return 'just now';
}

export function plural(count: number, word: string): string {
    return `${count} ${word}${count === 1 ? '' : 's'}`;
}
