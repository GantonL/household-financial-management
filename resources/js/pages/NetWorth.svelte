<script lang="ts">
    import { Badge } from '$components/ui/badge';
    import Amount from '../components/Amount.svelte';
    import Card from '../components/Card.svelte';
    import Chart from '../components/Chart.svelte';
    import DataTable from '../components/DataTable.svelte';
    import GoalCard from '../components/GoalCard.svelte';
    import Layout from '../components/Layout.svelte';
    import StatCard from '../components/StatCard.svelte';
    import TabNav from '../components/TabNav.svelte';
    import { t } from '../lib/i18n';
    import type { ChartConfig, Goal, Money, Tab, Table } from '../lib/types';
    import { inPlace } from '../lib/visit';

    type Data = {
        title: string;
        empty: boolean;
        notice: string;
        total: Money;
        liquid: Money;
        monthChange: Money;
        yearChange: Money;
        goal: Goal;
        ranges: Tab[];
        journey: ChartConfig;
        allocation: ChartConfig | null;
        liquidity: ChartConfig | null;
        changes: Table;
        excluded: { name: string; balance: Money }[] | null;
    };

    let { data }: { data: Data } = $props();

    const splits = $derived(
        [
            { title: 'chart.allocation', config: data.allocation },
            { title: 'chart.liquidity', config: data.liquidity },
        ].filter((s) => s.config),
    );
</script>

<Layout title={data.title}>
    <h1 class="text-center text-2xl font-bold">{t('nav.wealth')}</h1>
    {#if data.notice}<Badge variant="warn" class="whitespace-normal">{data.notice}</Badge>{/if}
    {#if data.empty}
        <a
            href="/networth/assets"
            class="block rounded-3xl bg-accent px-5 py-4 text-center font-semibold text-accent-foreground"
            {@attach inPlace}>{t('networth.start')}</a
        >
    {:else}
        <div class="grid gap-4 sm:grid-cols-2">
            <StatCard label={t('stat.total')} icon="Σ" money={data.total} />
            <StatCard label={t('stat.liquid')} icon="≈" money={data.liquid} />
            <StatCard label={t('stat.monthChange')} icon="±" money={data.monthChange} />
            <StatCard label={t('stat.yearChange')} icon="↗" money={data.yearChange} />
        </div>
        <GoalCard goal={data.goal} />
        <Card title={t('chart.journey')}>
            <TabNav tabs={data.ranges} />
            <Chart label={t('chart.journey')} config={data.journey} class="h-96" />
        </Card>
        {#if splits.length}
            <div class="grid gap-4 sm:grid-cols-2">
                {#each splits as split (split.title)}
                    <Card title={t(split.title)}><Chart label={t(split.title)} config={split.config!} /></Card>
                {/each}
            </div>
        {/if}
        <Card title={t('networth.changes')}>
            <DataTable table={data.changes} />
        </Card>
        {#if data.excluded?.length}
            <Card title={t('networth.excluded')}>
                <ul>
                    {#each data.excluded as account, i (i)}
                        <li class="flex justify-between gap-2 py-2">
                            <span>{account.name}</span>
                            <Amount money={account.balance} />
                        </li>
                    {/each}
                </ul>
            </Card>
        {/if}
    {/if}
</Layout>
