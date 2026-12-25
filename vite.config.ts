import inertia from '@inertiajs/vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import laravel from 'laravel-vite-plugin';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';

const path = (dir: string) => fileURLToPath(new URL(`./resources/js/${dir}`, import.meta.url));

export default defineConfig({
    plugins: [
        laravel({ input: ['resources/css/app.css', 'resources/js/app.ts'], refresh: false, detectTls: false }),
        inertia(),
        svelte(),
        tailwindcss(),
    ],
    resolve: { alias: { $lib: path('lib'), $components: path('components') } },
    server: { host: '127.0.0.1', watch: { ignored: ['**/storage/**'] } },
});
