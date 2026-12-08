import { Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { plural, promptUrl, timeAgo } from '@/lib/prompts';
import type { PromptSummary } from '@/types';

interface Props {
    prompt: PromptSummary;
    rank: number;
}

export default function PromptRow({ prompt, rank }: Props) {
    const url = promptUrl(prompt);

    return (
        <li className="flex gap-3 py-3">
            <span className="w-8 shrink-0 pt-0.5 text-right text-sm text-muted-foreground tabular-nums">{rank}.</span>
            <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                    <Link href={url} className="font-medium hover:underline">
                        {prompt.title}
                    </Link>
                    {prompt.tags.map((tag) => (
                        <Badge key={tag.slug} variant="secondary">
                            {tag.name}
                        </Badge>
                    ))}
                </div>
                <p className="mt-1 text-xs text-muted-foreground">
                    {plural(prompt.score, 'point')} by {prompt.author.username}{' '}
                    <time dateTime={prompt.createdAt}>{timeAgo(prompt.createdAt)}</time> ·{' '}
                    <Link href={`${url}#comments`} className="hover:underline">
                        {plural(prompt.commentCount, 'comment')}
                    </Link>
                </p>
            </div>
        </li>
    );
}
