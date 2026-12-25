<script lang="ts">
    import { Button } from '$components/ui/button';
    import Card from '../components/Card.svelte';
    import DataTable from '../components/DataTable.svelte';
    import Layout from '../components/Layout.svelte';
    import PreferencesForm from '../components/PreferencesForm.svelte';
    import Toolbar from '../components/Toolbar.svelte';
    import { openForm } from '../lib/dialogs.svelte';
    import { t } from '../lib/i18n';
    import type { Filter, Table } from '../lib/types';
    import { inPlace } from '../lib/visit';

    type Data = {
        title: string;
        add: string;
        tabs: { label: string; href: string; active: boolean }[] | null;
        filters: Filter[];
        table: Table;
        preferences: { forecastMonths: string; effects: boolean } | null;
    };

    let { data }: { data: Data } = $props();
</script>

<Layout title={data.title}>
    <h1 class="text-center text-2xl font-bold">{data.title}</h1>
    {#if data.tabs?.length}
        <nav class="flex flex-wrap justify-center gap-1 text-sm">
            {#each data.tabs as tab (tab.href)}
                <Button
                    href={tab.href}
                    variant="ghost"
                    size="sm"
                    aria-current={tab.active ? 'page' : undefined}
                    class="aria-[current=page]:bg-primary aria-[current=page]:text-primary-foreground"
                    {@attach inPlace}>{tab.label}</Button
                >
            {/each}
        </nav>
    {/if}
    <Card>
        {#if data.preferences}
            <PreferencesForm {...data.preferences} />
        {:else}
            <div class="mb-3 flex justify-end">
                <Button onclick={() => openForm(data.add)}>+ {t('action.add')}</Button>
            </div>
            {#key data.add}
                <Toolbar filters={data.filters} />
                <DataTable table={data.table} />
            {/key}
        {/if}
    </Card>
</Layout>
