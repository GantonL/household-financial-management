<script lang="ts">
    import type { Snippet } from 'svelte';
    import * as Card from '$components/ui/card';

    let { title, children }: { title?: string; children: Snippet } = $props();
</script>

<Card.Root class="gap-3 [--card-spacing:--spacing(5)]">
    {#if title}
        <Card.Header><Card.Title><h2>{title}</h2></Card.Title></Card.Header>
    {/if}
    <Card.Content>{@render children()}</Card.Content>
</Card.Root>
