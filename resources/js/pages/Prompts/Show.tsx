import CopyButton from '@/components/CopyButton';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import AppLayout from '@/layouts/AppLayout';
import { plural, timeAgo } from '@/lib/prompts';
import type { PromptDetail } from '@/types';

export default function Show({ prompt }: { prompt: PromptDetail }) {
    return (
        <AppLayout>
            <article className="flex flex-col gap-4">
                <header className="flex flex-col gap-2">
                    <h1 className="text-xl font-semibold tracking-tight">{prompt.title}</h1>
                    <p className="text-xs text-muted-foreground">
                        {plural(prompt.score, 'point')} by {prompt.author.username}{' '}
                        <time dateTime={prompt.createdAt}>{timeAgo(prompt.createdAt)}</time> ·{' '}
                        {plural(prompt.commentCount, 'comment')}
                    </p>
                    {prompt.tags.length > 0 && (
                        <div className="flex flex-wrap gap-1.5">
                            {prompt.tags.map((tag) => (
                                <Badge key={tag.slug} variant="secondary">
                                    {tag.name}
                                </Badge>
                            ))}
                        </div>
                    )}
                </header>

                {prompt.description && <p className="whitespace-pre-line">{prompt.description}</p>}

                <section className="rounded-lg border bg-muted/40">
                    <div className="flex items-center justify-between border-b px-3 py-2">
                        <h2 className="text-sm font-medium">Prompt</h2>
                        <CopyButton text={prompt.body} />
                    </div>
                    <pre className="overflow-x-auto p-4 font-mono text-sm leading-relaxed whitespace-pre-wrap">
                        {prompt.body}
                    </pre>
                </section>

                {prompt.exampleOutput && (
                    <section className="flex flex-col gap-2">
                        <h2 className="text-sm font-medium">Example output</h2>
                        <pre className="overflow-x-auto rounded-lg border p-4 font-mono text-sm whitespace-pre-wrap">
                            {prompt.exampleOutput}
                        </pre>
                    </section>
                )}
            </article>

            <Separator className="my-8" />

            <section id="comments" className="flex flex-col gap-2">
                <h2 className="font-medium">Comments</h2>
                <p className="text-sm text-muted-foreground">No comments yet.</p>
            </section>
        </AppLayout>
    );
}
