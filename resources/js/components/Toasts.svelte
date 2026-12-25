<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import { t } from '../lib/i18n';
    import { dismiss, toasts } from '../lib/toasts.svelte';

    let box: HTMLDivElement;

    // A popover joins the top layer, so toasts stay above open dialogs.
    $effect(() => {
        const count = toasts.length;
        if (box.matches(':popover-open')) box.hidePopover();
        if (count) box.showPopover();
    });
</script>

<div bind:this={box} popover="manual" role="status" class="toasts">
    {#each toasts as item (item.id)}
        <div class="toast flex items-center gap-4 rounded-full bg-ink px-5 py-2.5 text-sm text-bg shadow-lg">
            <span>{item.text}</span>
            {#if item.undo}
                <button
                    type="button"
                    class="cursor-pointer font-semibold underline"
                    onclick={() => {
                        router.delete(item.undo!, { preserveScroll: true, preserveState: true });
                        dismiss(item.id);
                    }}>{t('toast.undo')}</button
                >
            {/if}
        </div>
    {/each}
</div>
