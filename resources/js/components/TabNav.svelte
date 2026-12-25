<script lang="ts">
    import { Button } from '$components/ui/button';
    import type { Tab } from '$lib/types';
    import { inPlace } from '$lib/visit';

    let { tabs }: { tabs: Tab[] } = $props();
</script>

<nav class="flex flex-wrap justify-center gap-1 text-sm">
    {#each tabs as tab (tab.href)}
        <Button
            href={tab.href}
            variant="ghost"
            size="sm"
            aria-current={tab.active ? 'page' : undefined}
            class="aria-[current=page]:bg-primary aria-[current=page]:text-primary-foreground"
            {@attach inPlace}>{tab.label}</Button
        >
    {/each}
</nav>
