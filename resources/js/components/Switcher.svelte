<script lang="ts">
    import { Button } from '$components/ui/button';
    import { slide } from '../lib/effects';
    import { t } from '../lib/i18n';
    import { inPlace } from '../lib/visit';

    let { prev, label, next }: { prev: string; label: string; next: string } = $props();

    const arrows = $derived([
        { dir: 'prev', href: prev, glyph: '‹' },
        { dir: 'next', href: next, glyph: '›' },
    ]);
</script>

{#snippet arrow(item: { dir: string; href: string; glyph: string })}
    <Button
        variant="ghost"
        size="icon"
        href={item.href}
        data-slide={item.dir}
        aria-label={t(`nav.${item.dir}`)}
        onclickcapture={() => (slide.direction = item.dir)}
        {@attach inPlace}
    >
        <span aria-hidden="true" class="inline-block text-xl rtl:-scale-x-100">{item.glyph}</span>
    </Button>
{/snippet}

<div class="flex items-center justify-center gap-4">
    {@render arrow(arrows[0])}
    <h1 class="min-w-44 text-center text-2xl font-bold">{label}</h1>
    {@render arrow(arrows[1])}
</div>
