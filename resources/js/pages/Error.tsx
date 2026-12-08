import { Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <Empty className="py-16">
            <EmptyHeader>
                <EmptyTitle className="text-4xl font-semibold tabular-nums">{error.status}</EmptyTitle>
                <EmptyDescription>{error.message}</EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
                <Button asChild variant="outline" size="sm">
                    <Link href="/">Back to the front page</Link>
                </Button>
            </EmptyContent>
        </Empty>
    );
}
