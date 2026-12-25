<script lang="ts">
    import { page } from '@inertiajs/svelte';
    import ChartJS from 'chart.js/auto';
    import { reducedMotion } from '../lib/effects';
    import type { ChartConfig } from '../lib/types';
    import { visit } from '../lib/visit';

    let { label, config }: { label: string; config: ChartConfig } = $props();

    const palette = ['primary-strong', 'chart-expense', 'warn', 'primary', 'muted-foreground', 'expense', 'income', 'border'];
    const scheme = matchMedia('(prefers-color-scheme: dark)');
    let canvas: HTMLCanvasElement;
    let schemeChanges = $state(0);

    $effect(() => {
        const changed = () => schemeChanges++;
        scheme.addEventListener('change', changed);
        return () => scheme.removeEventListener('change', changed);
    });

    // Canvas cannot resolve light-dark(), so let the browser compute it on a probe.
    function color(name: string) {
        const probe = document.body.appendChild(document.createElement('i'));
        probe.style.color = `var(${name})`;
        const value = getComputedStyle(probe).color;
        probe.remove();
        return value;
    }

    function draw({ type, labels, links, series }: ChartConfig) {
        ChartJS.defaults.font.family = getComputedStyle(document.body).fontFamily;
        ChartJS.defaults.color = color('--color-muted-foreground');
        const rtl = document.documentElement.dir === 'rtl';
        const round = type === 'doughnut';
        return new ChartJS(canvas, {
            type,
            data: {
                labels,
                datasets: series.map((s) => ({
                    label: s.label,
                    data: s.data,
                    backgroundColor: round ? s.data.map((_, i) => color(`--color-${palette[i % palette.length]}`)) : color(s.color!),
                    borderRadius: round ? 0 : 8,
                    borderWidth: 0,
                })),
            },
            options: {
                maintainAspectRatio: false,
                animation: reducedMotion() ? false : { duration: 500 },
                scales: round
                    ? {}
                    : {
                          x: { reverse: rtl, grid: { display: false } },
                          y: { position: rtl ? 'right' : 'left', grid: { color: color('--color-border') } },
                      },
                plugins: { legend: { rtl }, tooltip: { rtl } },
                onHover: (e, hit) => ((e.native!.target as HTMLElement).style.cursor = hit.length && links?.length ? 'pointer' : ''),
                onClick: (_, hit) => {
                    if (hit.length && links?.length) visit(links[hit[0].index]);
                },
            },
        });
    }

    $effect(() => {
        const current = $state.snapshot(config);
        void [page.props.theme, page.props.lang, schemeChanges];
        let chart: ChartJS | undefined;
        let cancelled = false;
        // Waits for the font, and for the layout to apply the theme and direction.
        void document.fonts.ready.then(() =>
            requestAnimationFrame(() => {
                if (!cancelled) chart = draw(current);
            }),
        );
        return () => {
            cancelled = true;
            chart?.destroy();
        };
    });
</script>

<!-- svelte-ignore a11y_no_interactive_element_to_noninteractive_role -->
<div class="h-64" dir="ltr"><canvas bind:this={canvas} role="img" aria-label={label}></canvas></div>
