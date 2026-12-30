import Pagination from '@/components/Pagination';
import PromptRow from '@/components/PromptRow';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated, PromptSummary } from '@/types';

interface Props {
    title: string;
    prompts: Paginated<PromptSummary>;
}

export default function Index({ prompts }: Props) {
    const firstRank = prompts.from ?? 1;

    return (
        <AppLayout>
            {prompts.data.length === 0 ? (
                <p className="py-12 text-center text-muted-foreground">No prompts yet.</p>
            ) : (
                <ol className="divide-y">
                    {prompts.data.map((prompt, index) => (
                        <PromptRow key={prompt.id} prompt={prompt} rank={firstRank + index} />
                    ))}
                </ol>
            )}
            <Pagination links={prompts.links} />
        </AppLayout>
    );
}
