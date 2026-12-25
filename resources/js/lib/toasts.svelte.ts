import { router } from '@inertiajs/svelte';
import { t } from './i18n';

export type Toast = { id: number; text: string; undo?: string };

let next = 0;
export const toasts = $state<Toast[]>([]);

export function dismiss(id: number) {
    const i = toasts.findIndex((x) => x.id === id);
    if (i >= 0) toasts.splice(i, 1);
}

export function toast(text: string, undo?: string) {
    const id = ++next;
    toasts.push({ id, text, undo });
    setTimeout(() => dismiss(id), 4000);
}

/** Announces what the server did, or why it refused. */
export function listen() {
    router.on('flash', (event) => {
        const { toast: key, undo } = event.detail.flash as { toast?: string; undo?: string };
        if (key) toast(t(key), undo);
    });
    router.on('error', (event) => toast(String(Object.values(event.detail.errors)[0])));
}
