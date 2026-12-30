import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';

void createInertiaApp({
    serverHead: true,
    // Every page gets AppLayout unless it sets its own `Page.layout`.
    layout: () => AppLayout,
    progress: {
        color: '#F53003',
    },
});
