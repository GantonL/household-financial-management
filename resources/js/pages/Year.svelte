<script lang="ts">
    import Card from '../components/Card.svelte';
    import Charts from '../components/Charts.svelte';
    import DataTable from '../components/DataTable.svelte';
    import Layout from '../components/Layout.svelte';
    import Stats from '../components/Stats.svelte';
    import Switcher from '../components/Switcher.svelte';
    import Toolbar from '../components/Toolbar.svelte';
    import { t } from '../lib/i18n';
    import type { ChartConfig, Filter, Money, Table } from '../lib/types';

    type Data = {
        title: string;
        prev: string;
        next: string;
        income: Money;
        expense: Money;
        net: Money;
        averaged: number;
        filters: Filter[];
        table: Table;
        history: ChartConfig;
        categories: ChartConfig | null;
    };

    let { data }: { data: Data } = $props();
</script>

<Layout title={data.title}>
    <Switcher prev={data.prev} label={data.title} next={data.next} />
    <p class="text-center text-sm text-muted-foreground">{t('year.averages')} ({data.averaged})</p>
    {#key data.title}
        <Stats income={data.income} expense={data.expense} net={data.net} />
    {/key}
    <Card>
        <Toolbar filters={data.filters} />
        <DataTable table={data.table} />
    </Card>
    <Charts title={data.title} history={data.history} categories={data.categories} />
</Layout>
