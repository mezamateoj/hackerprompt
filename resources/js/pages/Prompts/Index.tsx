import { MessageSquareText } from 'lucide-react';

import Pagination from '@/components/Pagination';
import PromptRow from '@/components/PromptRow';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import type { Paginated, PromptSummary } from '@/types';

interface Props {
    title: string;
    prompts: Paginated<PromptSummary>;
}

export default function Index({ prompts }: Props) {
    if (prompts.data.length === 0) {
        return (
            <Empty>
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <MessageSquareText />
                    </EmptyMedia>
                    <EmptyTitle>No prompts yet</EmptyTitle>
                    <EmptyDescription>Be the first to share one.</EmptyDescription>
                </EmptyHeader>
            </Empty>
        );
    }

    const firstRank = prompts.from ?? 1;

    return (
        <>
            <ol className="divide-y">
                {prompts.data.map((prompt, index) => (
                    <PromptRow key={prompt.id} prompt={prompt} rank={firstRank + index} />
                ))}
            </ol>
            <Pagination links={prompts.links} />
        </>
    );
}
