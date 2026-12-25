<script lang="ts">
    import ChevronLeft from '@lucide/svelte/icons/chevron-left';
    import ChevronRight from '@lucide/svelte/icons/chevron-right';
    import { Button } from '$components/ui/button';
    import { slide } from '../lib/effects';
    import { t } from '$lib/i18n';
    import { inPlace } from '$lib/visit';

    let { prev, label, next, heading = 'h1' }: { prev: string; label: string; next: string; heading?: 'h1' | 'h2' } = $props();

    const arrows = $derived([
        { dir: 'prev', href: prev, Icon: ChevronLeft },
        { dir: 'next', href: next, Icon: ChevronRight },
    ]);
</script>

{#snippet arrow(item: { dir: string; href: string; Icon: typeof ChevronLeft })}
    <Button
        variant="ghost"
        size="icon"
        href={item.href || undefined}
        disabled={!item.href}
        data-slide={item.dir}
        aria-label={t(`nav.${item.dir}`)}
        onclickcapture={() => (slide.direction = item.dir)}
        {@attach inPlace}
    >
        <item.Icon class="cn-rtl-flip size-5" />
    </Button>
{/snippet}

<div class="flex items-center justify-center gap-4">
    {@render arrow(arrows[0])}
    <svelte:element this={heading} class={["min-w-44 text-center font-bold", heading === 'h1' ? 'text-2xl' : 'text-lg']}>{label}</svelte:element>
    {@render arrow(arrows[1])}
</div>
