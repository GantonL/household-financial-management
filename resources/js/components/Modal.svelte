<script lang="ts">
    import type { Snippet } from 'svelte';

    let { id, open, title, onclose, children }: { id: string; open: boolean; title: string; onclose: () => void; children: Snippet } =
        $props();
    let dialog: HTMLDialogElement;

    $effect(() => {
        if (open && !dialog.open) dialog.showModal();
        if (!open && dialog.open) dialog.close();
    });
</script>

<dialog {id} bind:this={dialog} {onclose} class="modal" aria-label={title}>
    {#if open}
        <h2 class="mb-3 text-lg font-bold">{title}</h2>
        {@render children()}
    {/if}
</dialog>
