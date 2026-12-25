<script lang="ts">
    import { t } from '../lib/i18n';
    import type { ChartConfig } from '../lib/types';
    import Card from './Card.svelte';
    import Chart from './Chart.svelte';

    let { title, history, categories }: { title: string; history: ChartConfig; categories: ChartConfig | null } = $props();
</script>

<Card {title}><Chart label={title} config={history} /></Card>
{#if categories}
    <Card title={t('chart.categories')}><Chart label={t('chart.categories')} config={categories} /></Card>
{/if}
