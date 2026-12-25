<script lang="ts">
    import type { Snippet } from 'svelte';

    let { title, children }: { title?: string; children: Snippet } = $props();
</script>

<section class="card">
    {#if title}<h2 class="mb-3 font-semibold">{title}</h2>{/if}
    {@render children()}
</section>
