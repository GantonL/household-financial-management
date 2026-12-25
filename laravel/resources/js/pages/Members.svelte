<script lang="ts">
    import { router, useForm } from '@inertiajs/svelte';
    import ConfirmModal, { type Question } from '../components/ConfirmModal.svelte';
    import Layout from '../components/Layout.svelte';
    import Modal from '../components/Modal.svelte';
    import { t } from '../lib/i18n';

    type Member = { id: number; name: string };
    type Query = { q: string; sort: string; dir: string };

    let { members, query }: { members: Member[]; query: Query } = $props();

    const form = useForm({ name: '' });
    let editing = $state<number | 'new' | null>(null);
    let question = $state<Question | null>(null);

    function edit(member?: Member) {
        form.clearErrors();
        form.name = member?.name ?? '';
        editing = member?.id ?? 'new';
    }

    function save(event: SubmitEvent) {
        event.preventDefault();
        const options = { preserveScroll: true, onSuccess: () => (editing = null) };
        if (editing === 'new') return form.post('/members', options);
        const id = editing;
        question = { text: t('confirm.edit'), run: () => form.put(`/members/${id}`, options) };
    }

    function remove(member: Member) {
        question = {
            text: t('confirm.delete'),
            danger: true,
            run: () => router.delete(`/members/${member.id}`, { preserveScroll: true }),
        };
    }

    function reload(changes: Partial<Query>) {
        const data = Object.fromEntries(Object.entries({ ...query, ...changes }).filter(([, v]) => v));
        router.get('/members', data, { preserveState: true, preserveScroll: true, replace: true });
    }

    let timer: ReturnType<typeof setTimeout>;
    function search(q: string) {
        clearTimeout(timer);
        timer = setTimeout(() => reload({ q }), 300);
    }

    const columns = [
        { key: '', label: '#' },
        { key: 'name', label: 'field.name' },
    ];
    const toggle = (sort: string) => reload({ sort, dir: query.sort === sort && query.dir !== 'desc' ? 'desc' : 'asc' });
</script>

<svelte:head><title>{t('tab.members')}</title></svelte:head>

<Layout>
    <h1 class="text-center text-2xl font-bold">{t('tab.members')}</h1>
    <section class="card">
        <div class="mb-3 flex gap-2">
            <input
                type="search"
                class="input flex-1"
                value={query.q}
                placeholder={t('filter.search')}
                aria-label={t('filter.search')}
                oninput={(e) => search(e.currentTarget.value)}
            />
            <button type="button" class="btn btn-primary" onclick={() => edit()}>+ {t('action.add')}</button>
        </div>
        {#if members.length === 0}
            <p class="py-6 text-center text-muted">{t('list.emptyTitle')}</p>
        {:else}
            <table class="w-full text-sm">
                <thead>
                    <tr class="border-b border-line text-muted">
                        {#each columns as column (column.label)}
                            <th
                                class="py-2 pe-3 text-start font-medium"
                                aria-sort={query.sort === column.key
                                    ? query.dir === 'desc'
                                        ? 'descending'
                                        : 'ascending'
                                    : undefined}
                            >
                                <button type="button" class="cursor-pointer" onclick={() => toggle(column.key)}>
                                    {column.key ? t(column.label) : column.label}
                                    {query.sort === column.key ? (query.dir === 'desc' ? '▾' : '▴') : '↕'}
                                </button>
                            </th>
                        {/each}
                        <th><span class="sr-only">{t('action.actions')}</span></th>
                    </tr>
                </thead>
                <tbody>
                    {#each members as member, i (member.id)}
                        <tr class="entry border-b border-line last:border-0 hover:bg-primary-soft">
                            <td class="py-3 pe-3">{i + 1}</td>
                            <td class="py-3 pe-3">
                                <button type="button" class="cursor-pointer font-medium" onclick={() => edit(member)}>
                                    <bdi>{member.name}</bdi>
                                </button>
                            </td>
                            <td class="text-end whitespace-nowrap">
                                <button type="button" class="btn btn-ghost" aria-label={t('action.edit')} onclick={() => edit(member)}>✎</button>
                                <button type="button" class="btn btn-ghost" aria-label={t('action.delete')} onclick={() => remove(member)}>✕</button>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        {/if}
    </section>

    <Modal open={editing !== null} title={t(editing === 'new' ? 'add.members' : 'edit.members')} onclose={() => (editing = null)}>
        <form onsubmit={save} class="space-y-3" novalidate>
            <label class="block space-y-1 text-sm">
                <span class="text-muted">{t('field.name')}</span>
                <input class="input" bind:value={form.name} maxlength="100" />
            </label>
            {#if form.errors.name}<p class="text-sm text-expense">{form.errors.name}</p>{/if}
            <div class="flex justify-end gap-2 pt-2">
                <button type="button" class="btn btn-ghost" onclick={() => (editing = null)}>{t('form.cancel')}</button>
                <button type="submit" class="btn btn-primary" disabled={form.processing}>{t('form.save')}</button>
            </div>
        </form>
    </Modal>

    <ConfirmModal bind:question />
</Layout>
