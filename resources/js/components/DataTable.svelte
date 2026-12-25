<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import Check from '@lucide/svelte/icons/check';
    import Pencil from '@lucide/svelte/icons/pencil';
    import X from '@lucide/svelte/icons/x';
    import { Badge } from '$components/ui/badge';
    import { Button } from '$components/ui/button';
    import * as UI from '$components/ui/table';
    import { ask, openForm } from '../lib/dialogs.svelte';
    import { t } from '../lib/i18n';
    import type { Row, Table } from '../lib/types';
    import { inPlace, setQuery, visit } from '../lib/visit';
    import Amount from './Amount.svelte';
    import EmptyState from './EmptyState.svelte';

    let { table }: { table: Table } = $props();

    const options = { preserveScroll: true, preserveState: true };

    const sortBy = (key: string) => setQuery({ sort: key, dir: table.sort === key && !table.desc ? 'desc' : 'asc' });

    function open(row: Row, event: MouseEvent) {
        if ((event.target as Element).closest('a, button')) return;
        if (row.edit) openForm(row.edit);
        else if (row.href) visit(row.href);
    }
</script>

{#snippet action(label: string, Icon: typeof Check, run: () => void)}
    <Button variant="ghost" size="icon-sm" title={label} aria-label={label} onclick={run}><Icon /></Button>
{/snippet}

{#if table.rows.length === 0}
    <EmptyState title={table.empty} body={table.emptyBody} />
{:else}
    <UI.Root>
        <UI.Header>
            <UI.Row class="hover:bg-transparent">
                {#each table.columns as column (column.key)}
                    <UI.Head
                        class={['px-1', column.wide && 'max-sm:hidden']}
                        aria-sort={table.sort === column.key ? (table.desc ? 'descending' : 'ascending') : undefined}
                    >
                        <Button variant="ghost" size="sm" class="px-1" onclick={() => sortBy(column.key)}>
                            {column.label}
                            <span class={[table.sort !== column.key && 'opacity-30']}>{table.sort === column.key ? (table.desc ? '▾' : '▴') : '↕'}</span>
                        </Button>
                    </UI.Head>
                {/each}
                <UI.Head><span class="sr-only">{t('action.actions')}</span></UI.Head>
            </UI.Row>
        </UI.Header>
        <UI.Body>
            {#each table.rows as row, n (row.edit ?? row.href ?? n)}
                <UI.Row
                    class={['entry hover:bg-accent', (row.edit || row.href) && 'cursor-pointer']}
                    onclick={(e: MouseEvent) => open(row, e)}
                >
                    {#each row.cells as cell, i (i)}
                        <UI.Cell class={['py-3 ps-2 pe-3 whitespace-normal', table.columns[i].wide && 'max-sm:hidden']}>
                            {#if cell.money}
                                <Amount money={cell.money} />
                            {:else if i === 1 && row.edit}
                                <button type="button" class="cursor-pointer text-start font-medium" onclick={() => openForm(row.edit!)}>{cell.text}</button>
                            {:else if i === 0 && row.href}
                                <a class="font-medium" href={row.href} {@attach inPlace}>{cell.text}</a>
                            {:else}
                                <bdi>{cell.text}</bdi>
                            {/if}
                            {#if cell.badge}<Badge variant="warn" class="ms-1"><bdi>{cell.badge}</bdi></Badge>{/if}
                        </UI.Cell>
                    {/each}
                    <UI.Cell class="text-end">
                        {#if row.confirm}
                            {@render action(t('action.markDone'), Check, () =>
                                ask(t('confirm.happened'), () => router.post(row.confirm!, {}, options)),
                            )}
                        {/if}
                        {#if row.edit}
                            {@render action(t('action.edit'), Pencil, () => openForm(row.edit!))}
                        {/if}
                        {#if row.delete}
                            {@render action(t('action.delete'), X, () =>
                                ask(t('confirm.delete'), () => router.delete(row.delete!, options), true),
                            )}
                        {/if}
                    </UI.Cell>
                </UI.Row>
            {/each}
        </UI.Body>
    </UI.Root>
{/if}
