<script lang="ts">
    import { router } from '@inertiajs/svelte';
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

{#snippet action(label: string, glyph: string, run: () => void)}
    <button type="button" class="btn btn-ghost !px-2" title={label} aria-label={label} onclick={run}>{glyph}</button>
{/snippet}

{#if table.rows.length === 0}
    <EmptyState title={table.empty} body={table.emptyBody} />
{:else}
    <div class="overflow-x-auto">
        <table class="w-full text-sm">
            <thead>
                <tr class="border-b border-line text-muted">
                    {#each table.columns as column (column.key)}
                        <th
                            class={['py-2 pe-3 text-start font-medium', column.wide && 'max-sm:hidden']}
                            aria-sort={table.sort === column.key ? (table.desc ? 'descending' : 'ascending') : undefined}
                        >
                            <button type="button" class="cursor-pointer whitespace-nowrap hover:text-ink" onclick={() => sortBy(column.key)}>
                                {column.label}
                                <span class={[table.sort !== column.key && 'opacity-30']}>{table.sort === column.key ? (table.desc ? '▾' : '▴') : '↕'}</span>
                            </button>
                        </th>
                    {/each}
                    <th><span class="sr-only">{t('action.actions')}</span></th>
                </tr>
            </thead>
            <tbody>
                {#each table.rows as row, n (row.edit ?? row.href ?? n)}
                    <tr
                        class="entry border-b border-line transition-colors last:border-0 hover:bg-primary-soft"
                        data-row={row.edit || row.href ? '' : undefined}
                        onclick={(e) => open(row, e)}
                    >
                        {#each row.cells as cell, i (i)}
                            <td class={['py-3 pe-3', table.columns[i].wide && 'max-sm:hidden']}>
                                {#if cell.money}
                                    <Amount money={cell.money} />
                                {:else if i === 1 && row.edit}
                                    <button type="button" class="cursor-pointer text-start font-medium" onclick={() => openForm(row.edit!)}>{cell.text}</button>
                                {:else if i === 0 && row.href}
                                    <a class="font-medium" href={row.href} {@attach inPlace}>{cell.text}</a>
                                {:else}
                                    <bdi>{cell.text}</bdi>
                                {/if}
                                {#if cell.badge}<span class="badge ms-1 bg-warn-soft text-warn">{cell.badge}</span>{/if}
                            </td>
                        {/each}
                        <td class="text-end whitespace-nowrap">
                            {#if row.confirm}
                                {@render action(t('action.markDone'), '✓', () =>
                                    ask(t('confirm.happened'), () => router.post(row.confirm!, {}, options)),
                                )}
                            {/if}
                            {#if row.edit}
                                {@render action(t('action.edit'), '✎', () => openForm(row.edit!))}
                            {/if}
                            {#if row.delete}
                                {@render action(t('action.delete'), '✕', () =>
                                    ask(t('confirm.delete'), () => router.delete(row.delete!, options), true),
                                )}
                            {/if}
                        </td>
                    </tr>
                {/each}
            </tbody>
        </table>
    </div>
{/if}
