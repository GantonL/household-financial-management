<script lang="ts">
    import { page, router } from '@inertiajs/svelte';
    import type { Snippet } from 'svelte';
    import { Badge } from '$components/ui/badge';
    import { Button } from '$components/ui/button';
    import * as Sidebar from '$components/ui/sidebar';
    import { Toaster } from '$components/ui/sonner';
    import { openForm } from '../lib/dialogs.svelte';
    import { rain, shortcuts } from '../lib/effects';
    import { t } from '../lib/i18n';
    import AppSidebar from './AppSidebar.svelte';
    import ConfirmModal from './ConfirmModal.svelte';
    import Editor from './Editor.svelte';

    let { title, children }: { title: string; children: Snippet } = $props();

    const themes = ['auto', 'light', 'dark'];
    let sidebarOpen = $state(
        typeof document === 'undefined' ? true : !document.cookie.match(/(?:^|;\s*)sidebar_state=false/),
    );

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

<Sidebar.Provider bind:open={sidebarOpen}>
    <div class="flex min-h-svh w-full">
        <AppSidebar />
        <div class="relative flex min-w-0 flex-1 flex-col bg-background">
            <header class="sticky top-0 z-20 flex h-14 items-center gap-2 border-b bg-card px-4">
                <Sidebar.Trigger data-sidebar-toggle aria-label={t('nav.toggleSidebar')} />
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
            </header>

            <main class="mx-auto w-full max-w-4xl space-y-6 px-4 pt-6 pb-28">
                {#if page.props.ratesLive === false}
                    <Badge variant="warn" class="whitespace-normal" data-rates-warning>{t('warning.ratesOffline')}</Badge>
                {/if}
                {@render children()}
            </main>
        </div>
    </div>
</Sidebar.Provider>

<Button data-fab class="fixed end-6 bottom-6 z-40 size-14 text-3xl font-normal shadow-lg" aria-label={t('form.add')} onclick={add}>+</Button>
<Editor />
<ConfirmModal />
<Toaster
    theme={theme === 'auto' ? 'system' : (theme as 'light' | 'dark')}
    position="bottom-center"
    duration={4000}
    dir={page.props.lang === 'he' ? 'rtl' : 'ltr'}
/>
