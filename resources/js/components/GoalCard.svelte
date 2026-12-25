<script lang="ts">
    import { Button } from '$components/ui/button';
    import { Progress } from '$components/ui/progress';
    import { openForm } from '$lib/dialogs.svelte';
    import { t } from '$lib/i18n';
    import type { Goal } from '$lib/types';
    import Amount from './Amount.svelte';
    import Card from './Card.svelte';

    let { goal }: { goal: Goal } = $props();

    const percent = (n: number) => `${n.toFixed(1)}%`;
    const bars = $derived([
        { label: 'goal.liquid', value: goal.liquidPercent, class: 'h-4' },
        { label: 'goal.total', value: goal.totalPercent, class: 'h-1.5 opacity-60' },
    ]);
</script>

<Card title={t('goal.title')}>
    <div class="space-y-4" data-goal>
        {#if goal.target.minor > 0}
            <p class="flex flex-wrap items-baseline justify-between gap-2">
                <span class="text-4xl font-bold text-primary-strong"><bdi dir="ltr">{percent(goal.liquidPercent)}</bdi></span>
                <span class="text-muted-foreground">{t('goal.target')} <Amount money={goal.target} /></span>
            </p>
            {#each bars as bar (bar.label)}
                <div>
                    <p class="mb-1 flex justify-between text-xs text-muted-foreground">
                        <span>{t(bar.label)}</span><bdi dir="ltr">{percent(bar.value)}</bdi>
                    </p>
                    <div class="relative">
                        <Progress value={Math.max(0, Math.min(bar.value, 100))} class={[bar.class, 'rtl:-scale-x-100']} aria-label={t(bar.label)} />
                        {#each [25, 50, 75] as milestone (milestone)}
                            <span class="absolute inset-y-0 w-px bg-foreground/25" style="inset-inline-start: {milestone}%"></span>
                        {/each}
                    </div>
                </div>
            {/each}
            <dl class="grid gap-3 sm:grid-cols-2">
                <div class="rounded-2xl bg-accent px-4 py-3 text-accent-foreground">
                    <dt class="text-xs">{t('goal.date')}</dt>
                    <dd class="text-xl font-bold" data-freedom-date>{goal.reached}</dd>
                </div>
                <div class="rounded-2xl bg-accent px-4 py-3 text-accent-foreground">
                    <dt class="text-xs">{t('goal.months')}</dt>
                    <dd class="text-xl font-bold">{goal.monthsCovered}</dd>
                </div>
            </dl>
            <ul class="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
                {#each goal.scenarios ?? [] as scenario (scenario.rate)}
                    <li><bdi dir="ltr" class="font-medium">{scenario.rate}</bdi> · {scenario.date}</li>
                {/each}
            </ul>
            <p class="flex flex-wrap gap-x-4 text-xs text-muted-foreground">
                <span>{t('field.monthly_expense')} <Amount money={goal.expense} /></span>
                <span>{t('field.monthly_saving')} <Amount money={goal.saving} /></span>
                <span>{t('field.withdrawal_rate')} <bdi dir="ltr">{goal.withdrawal}</bdi></span>
            </p>
        {:else}
            <p class="text-muted-foreground">{t('goal.setup')}</p>
        {/if}
        <Button variant="outline" data-edit-goal onclick={() => openForm('/networth/goal')}>{t('goal.edit')}</Button>
    </div>
</Card>
