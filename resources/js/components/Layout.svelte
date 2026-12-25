<script lang="ts">
    import { page, router } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';
    import { Button } from '$components/ui/button';
    import { Toaster } from '$components/ui/sonner';
    import { openForm } from '../lib/dialogs.svelte';
    import { rain, shortcuts } from '../lib/effects';
    import { t } from '../lib/i18n';
    import { inPlace } from '../lib/visit';
    import ConfirmModal from './ConfirmModal.svelte';
    import Editor from './Editor.svelte';

    let { title, children }: { title: string; children: Snippet } = $props();

    const themes = ['auto', 'light', 'dark'];
    const navigation = [
        ['/', 'nav.month'],
        ['/year', 'nav.year'],
        ['/forecast', 'nav.forecast'],
        ['/recurring', 'nav.recurring'],
        ['/settings', 'nav.settings'],
    ];
    const path = $derived(page.url.split('?')[0]);

    const add = () => openForm('/form/entries');

    // Shown at once, so quick clicks cycle without waiting for the server.
    let theme = $derived(page.props.theme as string);

    function prefer(values: { lang?: string; theme?: string }) {
        router.put('/preferences', values, { preserveScroll: true });
    }

    // The root element is server rendered, so it is updated here too.
    $effect(() => {
        const lang = page.props.lang as string;
        Object.assign(document.documentElement, { lang, dir: lang === 'he' ? 'rtl' : 'ltr' });
        document.documentElement.dataset.theme = theme;
    });

    $effect(() => shortcuts(add));

    let snowed = false;
    $effect(() => {
        const now = new Date();
        if (snowed || now.getMonth() !== 11 || now.getDate() !== 25) return;
        snowed = !!sessionStorage.getItem('snowed');
        if (snowed) return;
        sessionStorage.setItem('snowed', '1');
        rain(['❄️'], 25);
    });
</script>

<svelte:head><title>{title}</title></svelte:head>

<header class="border-b bg-card">
    <div class="mx-auto flex max-w-4xl flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
        <nav class="order-last flex w-full flex-wrap gap-1 text-sm sm:order-none sm:w-auto">
            {#each navigation as [href, key] (href)}
                <Button
                    {href}
                    variant="ghost"
                    size="sm"
                    aria-current={path === href ? 'page' : undefined}
                    class="aria-[current=page]:bg-accent aria-[current=page]:text-accent-foreground"
                    {@attach inPlace}>{t(key)}</Button
                >
            {/each}
        </nav>
        <div class="ms-auto flex gap-2">
            <Button variant="ghost" data-lang-toggle onclick={() => prefer({ lang: page.props.lang === 'he' ? 'en' : 'he' })}>
                {t('lang.switch')}
            </Button>
            <Button
                variant="ghost"
                data-theme-toggle
                aria-label={t('theme.toggle')}
                onclick={() => prefer({ theme: (theme = themes[(themes.indexOf(theme) + 1) % 3]) })}
            >
                {t(`theme.${theme}`)}
            </Button>
        </div>
    </div>
</header>

<main class="mx-auto max-w-4xl space-y-6 px-4 pt-6 pb-28">
    {@render children()}
</main>

<Button data-fab class="fixed end-6 bottom-6 z-40 size-14 text-3xl font-normal shadow-lg" aria-label={t('form.add')} onclick={add}>+</Button>
<Editor />
<ConfirmModal />
<Toaster
    theme={theme === 'auto' ? 'system' : (theme as 'light' | 'dark')}
    position="bottom-center"
    duration={4000}
    dir={page.props.lang === 'he' ? 'rtl' : 'ltr'}
/>
