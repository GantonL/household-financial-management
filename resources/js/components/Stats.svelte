<script lang="ts">
    import { t } from '../lib/i18n';
    import type { Money } from '../lib/types';
    import StatCard from './StatCard.svelte';

    type Props = {
        income: Money;
        expense: Money;
        net: Money;
        links?: { income: string; expense: string; net: string };
    };

    let { income, expense, net, links }: Props = $props();
</script>

<div class="grid gap-4 sm:grid-cols-3">
    <StatCard label={t('stat.income')} icon="↓" money={income} href={links?.income} />
    <StatCard label={t('stat.expense')} icon="↑" money={expense} href={links?.expense} />
    <StatCard label={t('stat.net')} icon="=" money={net} href={links?.net} />
</div>
