<script lang="ts">
    import Amount from '../components/Amount.svelte';
    import Card from '../components/Card.svelte';
    import DataTable from '../components/DataTable.svelte';
    import Layout from '../components/Layout.svelte';
    import StatCard from '../components/StatCard.svelte';
    import Stats from '../components/Stats.svelte';
    import Toolbar from '../components/Toolbar.svelte';
    import { t } from '../lib/i18n';
    import type { Filter, Money, Table } from '../lib/types';

    type Data = {
        title: string;
        income: Money;
        expense: Money;
        net: Money;
        low: Money;
        high: Money;
        balance: Money;
        filters: Filter[];
        table: Table;
        past: { month: string; predicted: Money; actual: Money }[] | null;
    };

    let { data }: { data: Data } = $props();

    const links = { income: '/forecast?kind=income', expense: '/forecast?kind=expense', net: '/forecast' };
</script>

<Layout title={data.title}>
    <h1 class="text-center text-2xl font-bold">{data.title}</h1>
    <Stats income={data.income} expense={data.expense} net={data.net} {links} />
    <div class="grid gap-4 sm:grid-cols-2">
        <StatCard label={t('forecast.balance')} icon="₪" money={data.balance} />
        <Card title={t('forecast.range')}>
            <p class="flex flex-wrap gap-2 text-lg">
                <Amount money={data.low} />
                <span class="text-muted-foreground">–</span>
                <Amount money={data.high} />
            </p>
        </Card>
    </div>
    <Card title={t('forecast.lines')}>
        <Toolbar filters={data.filters} />
        <DataTable table={data.table} />
        <p class="mt-3 text-xs text-muted-foreground">{t('forecast.note')}</p>
    </Card>
    {#if data.past?.length}
        <Card title={t('forecast.past')}>
            <ul class="text-sm">
                {#each data.past as item (item.month)}
                    <li class="flex flex-wrap justify-between gap-2 py-2">
                        <span>{item.month}</span>
                        <span>
                            {t('forecast.predicted')}
                            <Amount money={item.predicted} />
                            · {t('forecast.actual')}
                            <Amount money={item.actual} />
                        </span>
                    </li>
                {/each}
            </ul>
        </Card>
    {/if}
</Layout>
