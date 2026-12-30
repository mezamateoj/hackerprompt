import { Link, usePage } from '@inertiajs/react';
import { ThemeProvider } from 'next-themes';
import type { ReactNode } from 'react';

import ThemeToggle from '@/components/ThemeToggle';
import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';
import { cn } from '@/lib/utils';

const nav = [
    { href: '/', label: 'top' },
    { href: '/new', label: 'new' },
];

// The default layout for every page (see app.tsx). It persists across
// visits, so the header and providers don't remount on navigation.
export default function AppLayout({ children }: { children: ReactNode }) {
    const { url } = usePage();
    const path = url.split('?')[0];

    return (
        // storageKey and attribute must match the no-flash script in resources/views/app.html.
        <ThemeProvider
            attribute="class"
            storageKey="theme"
            defaultTheme="system"
            enableSystem
            disableTransitionOnChange
        >
            <TooltipProvider>
                <div className="min-h-screen bg-background">
                    <header className="border-b">
                        <div className="mx-auto flex h-12 max-w-4xl items-center gap-6 px-4">
                            <Link href="/" prefetch className="font-semibold tracking-tight">
                                HackerPrompt
                            </Link>
                            <nav className="flex items-center gap-4 text-sm text-muted-foreground">
                                {nav.map((item) => (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        prefetch
                                        className={cn('hover:text-foreground', path === item.href && 'text-foreground')}
                                    >
                                        {item.label}
                                    </Link>
                                ))}
                            </nav>
                            <div className="ml-auto">
                                <ThemeToggle />
                            </div>
                        </div>
                    </header>
                    <main className="mx-auto max-w-4xl px-4 py-6">{children}</main>
                </div>
                <Toaster position="bottom-center" />
            </TooltipProvider>
        </ThemeProvider>
    );
}
