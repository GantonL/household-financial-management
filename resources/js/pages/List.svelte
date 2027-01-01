<script lang="ts">
    import { Badge } from '$components/ui/badge';
    import { Button } from '$components/ui/button';
    import Card from '../components/Card.svelte';
    import DataTable from '../components/DataTable.svelte';
    import Layout from '../components/Layout.svelte';
    import PreferencesForm from '../components/PreferencesForm.svelte';
    import Switcher from '../components/Switcher.svelte';
    import TabNav from '../components/TabNav.svelte';
    import Toolbar from '../components/Toolbar.svelte';
    import { openForm } from '../lib/dialogs.svelte';
    import { t } from '../lib/i18n';
    import type { Filter, Option, Tab, Table } from '../lib/types';

    type Data = {
        title: string;
        add: string;
        tabs: Tab[] | null;
        filters: Filter[];
        table: Table;
        preferences: { forecastMonths: string; effects: boolean } | null;
        period: { label: string; prev: string; next: string } | null;
        actions: Option[] | null;
        notice: string;
    };

    let { data }: { data: Data } = $props();
</script>

<Layout title={data.title}>
    <h1 class="text-center text-2xl font-bold">{data.title}</h1>
    {#if data.period}<Switcher {...data.period} heading="h2" />{/if}
    {#if data.notice}<Badge variant="warn" class="whitespace-normal">{data.notice}</Badge>{/if}
    {#if data.tabs?.length}<TabNav tabs={data.tabs} />{/if}
    <Card>
        {#if data.preferences}
            <PreferencesForm {...data.preferences} />
        {:else}
            <div class="mb-3 flex flex-wrap justify-end gap-2">
                {#each data.actions ?? [] as action (action.value)}
                    <Button variant="outline" data-action onclick={() => openForm(action.value)}>{action.label}</Button>
                {/each}
                <Button onclick={() => openForm(data.add)}>+ {t('action.add')}</Button>
            </div>
            {#key data.add}
                <Toolbar filters={data.filters} />
                <DataTable table={data.table} />
            {/key}
        {/if}
    </Card>
</Layout>
