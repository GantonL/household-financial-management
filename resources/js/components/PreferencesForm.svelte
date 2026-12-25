<script lang="ts">
    import { page, router } from '@inertiajs/svelte';
    import { untrack } from 'svelte';
    import { Badge } from '$components/ui/badge';
    import { Button } from '$components/ui/button';
    import { Checkbox } from '$components/ui/checkbox';
    import * as Field from '$components/ui/field';
    import { Input } from '$components/ui/input';
    import { ask } from '$lib/dialogs.svelte';
    import { t } from '$lib/i18n';

    let { forecastMonths, effects }: { forecastMonths: string; effects: boolean } = $props();

    let months = $state(untrack(() => Number(forecastMonths)));
    let animate = $state(untrack(() => effects));

    function save(event: SubmitEvent) {
        event.preventDefault();
        ask(t('confirm.edit'), () =>
            router.put('/settings', { forecast_months: months, effects: animate }, { preserveScroll: true, preserveState: true }),
        );
    }
</script>

<form data-preferences onsubmit={save}>
    <Field.Group class="gap-4">
        <Field.Field class="gap-1">
            <Field.Label for="forecast_months" class="text-muted-foreground">{t('field.forecast_months')}</Field.Label>
            <Input id="forecast_months" type="number" name="forecast_months" min="1" max="24" required bind:value={months} />
        </Field.Field>
        <Field.Field orientation="horizontal">
            <Checkbox id="effects" name="effects" bind:checked={animate} />
            <Field.Label for="effects">{t('field.effects')}</Field.Label>
        </Field.Field>
        <Button type="submit" class="self-start">{t('form.save')}</Button>
        <div class="space-y-2 border-t pt-4">
            <div class="flex items-center gap-2">
                <p class="text-sm font-medium">{t('rates.title')}</p>
                <Badge variant={page.props.ratesLive ? 'soft' : 'warn'}>{t(page.props.ratesLive ? 'rates.live' : 'rates.offline')}</Badge>
            </div>
            <p class="text-sm text-muted-foreground">{t('rates.note')}</p>
            <div class="flex flex-wrap gap-2">
                {#each Object.entries(page.props.rates as Record<string, string>) as [currency, rate]}
                    <Badge variant="outline">1 {currency} = {rate} ₪</Badge>
                {/each}
            </div>
        </div>
        <div class="border-t pt-4">
            <Button
                type="button"
                variant="outline"
                data-demo
                onclick={() => ask(t('confirm.demo'), () => router.post('/demo', {}, { preserveScroll: true, preserveState: true }))}
            >
                {t('action.demo')}
            </Button>
        </div>
    </Field.Group>
</form>
