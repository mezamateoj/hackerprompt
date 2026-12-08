import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { cn } from '@/lib/utils';

const nav = [
    { href: '/', label: 'top' },
    { href: '/new', label: 'new' },
];

export default function AppLayout({ children }: { children: ReactNode }) {
    const { url } = usePage();
    const path = url.split('?')[0];

    return (
        <div className="min-h-screen bg-background">
            <header className="border-b">
                <div className="mx-auto flex h-12 max-w-4xl items-center gap-6 px-4">
                    <Link href="/" className="font-semibold tracking-tight">
                        HackerPrompt
                    </Link>
                    <nav className="flex items-center gap-4 text-sm text-muted-foreground">
                        {nav.map((item) => (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={cn('hover:text-foreground', path === item.href && 'text-foreground')}
                            >
                                {item.label}
                            </Link>
                        ))}
                    </nav>
                </div>
            </header>
            <main className="mx-auto max-w-4xl px-4 py-6">{children}</main>
        </div>
    );
}
