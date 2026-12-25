<script lang="ts">
    import { onMount } from 'svelte';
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

<a {href} class={['card block', href && 'transition hover:-translate-y-0.5 hover:border-primary-strong']} {@attach inPlace}>
    <span class="flex items-center gap-2 text-sm text-muted">
        <span aria-hidden="true" class="grid size-6 place-items-center rounded-full bg-primary-soft text-primary-ink">{icon}</span>
        {label}
    </span>
    <span class="mt-1 block text-3xl font-bold"><bdi dir="ltr" class="tabular-nums">{counting ?? money.text}</bdi></span>
</a>
