<script lang="ts">
    import { page, router } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';
    import { t } from '../lib/i18n';
    import { dismiss, toast, toasts } from '../lib/toasts.svelte';

    let { children }: { children: Snippet } = $props();

    const themes = ['auto', 'light', 'dark'];

    function prefer(values: { lang?: string; theme?: string }) {
        router.put('/preferences', values, {
            preserveScroll: true,
            // The root element is server rendered, so update it here too.
            onSuccess: () => {
                const lang = page.props.lang as string;
                Object.assign(document.documentElement, { lang, dir: lang === 'he' ? 'rtl' : 'ltr' });
                document.documentElement.dataset.theme = page.props.theme as string;
            },
        });
    }

    $effect(() =>
        router.on('flash', (event) => {
            const { toast: key, undo } = event.detail.flash as { toast?: string; undo?: string };
            if (key) toast(t(key), undo);
        }),
    );
</script>

<header class="border-b border-line bg-surface">
    <div class="mx-auto flex max-w-4xl justify-end gap-2 px-4 py-3">
        <button type="button" class="btn btn-ghost" onclick={() => prefer({ lang: page.props.lang === 'he' ? 'en' : 'he' })}>
            {t('lang.switch')}
        </button>
        <button
            type="button"
            class="btn btn-ghost"
            aria-label={t('theme.toggle')}
            onclick={() => prefer({ theme: themes[(themes.indexOf(page.props.theme as string) + 1) % 3] })}
        >
            {t(`theme.${page.props.theme}`)}
        </button>
    </div>
</header>

<main class="mx-auto max-w-4xl space-y-6 px-4 pt-6 pb-28">
    {@render children()}
</main>

<div role="status" class="fixed inset-x-0 bottom-6 z-50 flex flex-col items-center gap-2">
    {#each toasts as item (item.id)}
        <div class="toast flex items-center gap-4 rounded-full bg-ink px-5 py-2.5 text-sm text-bg shadow-lg">
            <span>{item.text}</span>
            {#if item.undo}
                <button
                    type="button"
                    class="cursor-pointer font-semibold underline"
                    onclick={() => {
                        router.delete(item.undo!, { preserveScroll: true });
                        dismiss(item.id);
                    }}>{t('toast.undo')}</button
                >
            {/if}
        </div>
    {/each}
</div>
