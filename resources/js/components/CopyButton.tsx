import { Check, Copy } from 'lucide-react';
import { useEffect, useState } from 'react';
import { toast } from 'sonner';

import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { copyLater } from '@/lib/clipboard';

interface Props {
    // The text, or a function that fetches it when clicked.
    text: string | (() => Promise<string>);
    // Icon-only for dense rows; labelled for the prompt page.
    compact?: boolean;
}

export default function CopyButton({ text, compact = false }: Props) {
    const [copied, setCopied] = useState(false);

    useEffect(() => {
        if (!copied) return;
        const timer = setTimeout(() => setCopied(false), 2000);
        return () => clearTimeout(timer);
    }, [copied]);

    async function copy() {
        try {
            if (typeof text === 'string') {
                await navigator.clipboard.writeText(text);
            } else {
                await copyLater(text());
            }
            setCopied(true);
            toast.success('Prompt copied');
        } catch {
            toast.error("Couldn't copy the prompt");
        }
    }

    const icon = copied ? <Check /> : <Copy />;

    if (!compact) {
        return (
            <Button onClick={() => void copy()} size="sm">
                {icon}
                {copied ? 'Copied' : 'Copy prompt'}
            </Button>
        );
    }

    return (
        <Tooltip>
            <TooltipTrigger asChild>
                <Button
                    onClick={() => void copy()}
                    size="icon-xs"
                    variant="ghost"
                    aria-label="Copy prompt"
                    className="text-muted-foreground"
                >
                    {icon}
                </Button>
            </TooltipTrigger>
            <TooltipContent>Copy prompt</TooltipContent>
        </Tooltip>
    );
}
