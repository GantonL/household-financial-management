import { router } from '@inertiajs/svelte';
import { toast as show } from 'svelte-sonner';
import { t } from './i18n';

export function toast(text: string, undo?: string) {
    const action = undo && {
        label: t('toast.undo'),
        onClick: () => router.delete(undo, { preserveScroll: true, preserveState: true }),
    };
    show(text, { action: action || undefined });
}

/** Announces what the server did, or why it refused. */
export function listen() {
    router.on('flash', (event) => {
        const { toast: key, undo } = event.detail.flash as { toast?: string; undo?: string };
        if (key) toast(t(key), undo);
    });
    router.on('error', (event) => toast(String(Object.values(event.detail.errors)[0])));
}
