<script lang="ts">
    import { onMount } from 'svelte';
    import * as Card from '$components/ui/card';
    import { reducedMotion } from '../lib/effects';
    import type { Money } from '../lib/types';
    import { inPlace } from '../lib/visit';

    let { label, icon, money, href }: { label: string; icon: string; money: Money; href?: string } = $props();

    let counting = $state<string | null>(null);

    onMount(() => {
        if (reducedMotion()) return;
        const format = new Intl.NumberFormat('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
        const start = performance.now();
        let frame = requestAnimationFrame(function step(now) {
            const p = Math.max(0, Math.min((now - start) / 600, 1));
            const value = (money.minor / 100) * (1 - (1 - p) ** 3);
            counting = p === 1 ? null : `${value < 0 ? '-' : ''}${money.symbol}${format.format(Math.abs(value))}`;
            if (p < 1) frame = requestAnimationFrame(step);
        });
        return () => cancelAnimationFrame(frame);
    });
</script>

<a {href} class="group/stat block" {@attach inPlace}>
    <Card.Root class={['h-full [--card-spacing:--spacing(5)]', href && 'transition group-hover/stat:-translate-y-0.5 group-hover/stat:ring-primary-strong']}>
        <Card.Content>
            <span class="flex items-center gap-2 text-muted-foreground">
                <span aria-hidden="true" class="grid size-6 place-items-center rounded-full bg-accent text-accent-foreground">{icon}</span>
                {label}
            </span>
            <span class="mt-1 block text-3xl font-bold"><bdi dir="ltr" class="tabular-nums">{counting ?? money.text}</bdi></span>
        </Card.Content>
    </Card.Root>
</a>
