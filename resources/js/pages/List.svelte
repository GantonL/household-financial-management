<script lang="ts">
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
                <a
                    href={tab.href}
                    aria-current={tab.active ? 'page' : undefined}
                    class="rounded-full px-3 py-1.5 text-muted hover:bg-primary-soft aria-[current=page]:bg-primary aria-[current=page]:font-semibold aria-[current=page]:text-on-primary"
                    {@attach inPlace}>{tab.label}</a
                >
            {/each}
        </nav>
    {/if}
    <Card>
        {#if data.preferences}
            <PreferencesForm {...data.preferences} />
        {:else}
            <div class="mb-3 flex justify-end">
                <button type="button" class="btn btn-primary" onclick={() => openForm(data.add)}>+ {t('action.add')}</button>
            </div>
            {#key data.add}
                <Toolbar filters={data.filters} />
                <DataTable table={data.table} />
            {/key}
        {/if}
    </Card>
</Layout>
