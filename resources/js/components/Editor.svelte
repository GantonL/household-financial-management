<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import { ask, dialogs, openForm } from '../lib/dialogs.svelte';
    import { t } from '../lib/i18n';
    import { toast } from '../lib/toasts.svelte';
    import type { Form } from '../lib/types';
    import Field from './Field.svelte';
    import Modal from './Modal.svelte';

    const form = $derived(dialogs.form);
    let values = $state<Record<string, string>>({});
    let busy = $state(false);

    $effect(() => {
        if (form) values = Object.fromEntries(form.fields.map((f) => [f.name, f.value]));
    });

    const close = () => (dialogs.form = null);

    // Only the fields that apply to the chosen kind are shown, but all are sent.
    const shown = (showFor?: string) => !showFor || !values.kind || showFor.split(' ').includes(values.kind);

    function send(target: Form) {
        const answer = Number(values.amount) === 42;
        const data = { ...target.hidden, ...values };
        const options = {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (busy = true),
            onFinish: () => (busy = false),
            onSuccess: () => {
                close();
                if (answer) toast(t('egg.answer'));
            },
        };
        if (target.edit) router.put(target.action, data, options);
        else router.post(target.action, data, options);
    }

    function submit(event: SubmitEvent) {
        event.preventDefault();
        const target = form!;
        if (target.edit) ask(t('confirm.edit'), () => send(target));
        else send(target);
    }
</script>

<Modal id="editor" open={form !== null} title={form?.title ?? ''} onclose={close}>
    {#if form}
        {#if form.tabs?.length}
            <div class="mb-4 flex gap-1 rounded-full bg-bg p-1 text-sm">
                {#each form.tabs as tab (tab.value)}
                    <button
                        type="button"
                        aria-pressed={tab.value === form.active}
                        class={[
                            'flex-1 cursor-pointer rounded-full px-3 py-1.5 transition',
                            tab.value === form.active && 'bg-primary font-semibold text-on-primary',
                        ]}
                        onclick={() => openForm(tab.value)}>{tab.label}</button
                    >
                {/each}
            </div>
        {/if}
        <form data-form onsubmit={submit} class="space-y-3">
            {#each form.fields as field (form.action + field.name)}
                {#if shown(field.showFor)}
                    <Field {field} kind={values.kind} bind:value={values[field.name]} />
                {/if}
            {/each}
            {#if form.note}<p class="rounded-xl bg-warn-soft px-3 py-2 text-xs text-warn">{form.note}</p>{/if}
            <div class="flex flex-wrap justify-end gap-2 pt-2">
                {#if form.series}
                    <button type="button" class="btn btn-ghost me-auto" onclick={() => openForm(form.series!)}>
                        {t('action.editSeries')}
                    </button>
                {/if}
                <button type="button" class="btn btn-ghost" onclick={close}>{t('form.cancel')}</button>
                <button type="submit" class="btn btn-primary" disabled={busy}>{t('form.save')}</button>
            </div>
        </form>
    {/if}
</Modal>
