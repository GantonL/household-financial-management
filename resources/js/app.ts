import '@fontsource-variable/rubik';
import { createInertiaApp } from '@inertiajs/svelte';
import { listen } from './lib/toasts.svelte';

listen();
void createInertiaApp({ pages: './pages' });
