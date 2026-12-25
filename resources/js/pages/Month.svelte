<script lang="ts">
    import { Badge } from '$components/ui/badge';
    import { Button } from '$components/ui/button';
    import { Input } from '$components/ui/input';
    import Amount from '../components/Amount.svelte';
    import Card from '../components/Card.svelte';
    import Charts from '../components/Charts.svelte';
    import DataTable from '../components/DataTable.svelte';
    import Layout from '../components/Layout.svelte';
    import Stats from '../components/Stats.svelte';
    import Switcher from '../components/Switcher.svelte';
    import Toolbar from '../components/Toolbar.svelte';
    import { openForm } from '../lib/dialogs.svelte';
    import { celebrate, slide } from '../lib/effects';
    import { t } from '../lib/i18n';
    import type { ChartConfig, Filter, Money, Table } from '../lib/types';
    import { inPlace, visit } from '../lib/visit';

    type Bill = { name: string; date: string; href: string; amount: Money; expected: boolean; missing: boolean };
    type Data = {
        month: string;
        title: string;
        current: boolean;
        setup: boolean;
        prev: string;
        next: string;
        today: string;
        income: Money;
        expense: Money;
        net: Money;
        incomeLink: string;
        expenseLink: string;
        netLink: string;
        filters: Filter[];
        table: Table;
        bills: Bill[] | null;
        accounts: { name: string; balance: Money }[] | null;
        history: ChartConfig;
        categories: ChartConfig | null;
    };

    let { data }: { data: Data } = $props();

    $effect(() => celebrate(data.month, data.net.minor));

    // Slides only after a period arrow, not after other ways of getting here.
    function slideIn(node: HTMLElement) {
        if (!slide.direction) return;
        node.classList.add('slide', `slide-${slide.direction}`);
        slide.direction = '';
    }
</script>

<Layout title={data.title}>
    <Switcher prev={data.prev} label={data.title} next={data.next} />
    <div class="flex justify-center gap-2 text-sm">
        <Input
            type="month"
            class="w-auto"
            aria-label={t('field.month')}
            value={data.month}
            onchange={(e) => e.currentTarget.value && visit(`/?month=${e.currentTarget.value}`)}
        />
        {#if !data.current}<Button variant="ghost" href={data.today} {@attach inPlace}>{t('nav.today')}</Button>{/if}
    </div>
    {#if data.setup}
        <a
            href="/settings?tab=members"
            class="block rounded-3xl bg-accent px-5 py-4 text-center font-semibold text-accent-foreground"
            {@attach inPlace}>{t('setup.start')}</a
        >
    {/if}
    {#key data.month}
        <div class="space-y-6" data-month {@attach slideIn}>
            <Stats
                income={data.income}
                expense={data.expense}
                net={data.net}
                links={{ income: data.incomeLink, expense: data.expenseLink, net: data.netLink }}
            />
            {#if data.bills?.length}
                <Card title={t('cards.title')}>
                    <ul>
                        {#each data.bills as bill (bill.href)}
                            <li>
                                <Button
                                    variant="ghost"
                                    class="h-auto w-full justify-between gap-3 rounded-xl px-2 py-2 text-start font-normal text-foreground active:scale-100"
                                    onclick={() => openForm(bill.href)}
                                >
                                    <span>
                                        <span class="block">{bill.name}</span>
                                        <bdi dir="ltr" class="text-xs text-muted-foreground">{bill.date}</bdi>
                                    </span>
                                    {#if bill.missing}
                                        <Badge variant="warn">{t('cards.missing')}</Badge>
                                    {:else}
                                        <span class="flex items-center gap-2">
                                            {#if bill.expected}<Badge variant="soft">{t('badge.expected')}</Badge>{/if}
                                            <Amount money={bill.amount} />
                                        </span>
                                    {/if}
                                </Button>
                            </li>
                        {/each}
                    </ul>
                </Card>
            {/if}
            <Card title={t('list.title')}>
                <Toolbar filters={data.filters} />
                <DataTable table={data.table} />
            </Card>
            {#if data.accounts?.length}
                <Card title={t('accounts.title')}>
                    <ul>
                        {#each data.accounts as account, i (i)}
                            <li>
                                <a href="/settings?tab=accounts" class="flex justify-between rounded-xl px-2 py-2 hover:bg-accent" {@attach inPlace}>
                                    <span>{account.name}</span>
                                    <bdi dir="ltr" class="tabular-nums">{account.balance.text}</bdi>
                                </a>
                            </li>
                        {/each}
                    </ul>
                </Card>
            {/if}
            <Charts title={t('chart.history')} history={data.history} categories={data.categories} />
        </div>
    {/key}
</Layout>
