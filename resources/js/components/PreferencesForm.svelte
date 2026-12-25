<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import { untrack } from 'svelte';
    import { ask } from '../lib/dialogs.svelte';
    import { t } from '../lib/i18n';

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

<form data-preferences onsubmit={save} class="space-y-4">
    <label class="block space-y-1 text-sm">
        <span class="text-muted">{t('field.forecast_months')}</span>
        <input type="number" name="forecast_months" min="1" max="24" required class="input" bind:value={months} />
    </label>
    <label class="flex items-center gap-2 text-sm">
        <input type="checkbox" name="effects" class="size-4 accent-primary-strong" bind:checked={animate} />
        {t('field.effects')}
    </label>
    <button type="submit" class="btn btn-primary">{t('form.save')}</button>
</form>
