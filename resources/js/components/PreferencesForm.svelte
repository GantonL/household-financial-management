<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import { untrack } from 'svelte';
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
