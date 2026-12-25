import { router } from '@inertiajs/svelte';
import type { Form } from './types';

export type Question = { text: string; danger?: boolean; run: () => void };

/** The one editor and the one confirmation dialog of the app. */
export const dialogs = $state<{ form: Form | null; question: Question | null }>({ form: null, question: null });

export async function openForm(url: string) {
    const response = await fetch(url, { headers: { Accept: 'application/json' } });
    if (response.ok) dialogs.form = await response.json();
    else router.reload();
}

export function ask(text: string, run: () => void, danger = false) {
    dialogs.question = { text, run, danger };
}
