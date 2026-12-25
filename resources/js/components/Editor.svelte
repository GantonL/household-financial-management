<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import { Button } from '$components/ui/button';
    import * as Dialog from '$components/ui/dialog';
    import * as Field from '$components/ui/field';
    import * as Tabs from '$components/ui/tabs';
    import { ask, dialogs, openForm } from '../lib/dialogs.svelte';
    import { t } from '../lib/i18n';
    import { toast } from '../lib/toasts';
    import type { Form } from '../lib/types';
    import FormField from './FormField.svelte';

    // Kept after closing, so the content stays during the exit animation.
    let form = $state<Form | null>(null);
    let values = $state<Record<string, string>>({});
    let busy = $state(false);

    $effect(() => {
        if (dialogs.form) form = dialogs.form;
    });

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

<Dialog.Root open={dialogs.form !== null} onOpenChange={(open) => open || close()}>
    <Dialog.Content
        id="editor"
        class="max-h-[calc(100dvh-2rem)] overflow-y-auto"
        showCloseButton={false}
        interactOutsideBehavior="ignore"
        aria-describedby={undefined}
    >
        {#if form}
            <Dialog.Header>
                <Dialog.Title>{form.title}</Dialog.Title>
            </Dialog.Header>
            {#if form.tabs?.length}
                <Tabs.Root value={form.active} onValueChange={openForm}>
                    <Tabs.List class="w-full">
                        {#each form.tabs as tab (tab.value)}
                            <Tabs.Trigger value={tab.value}>{tab.label}</Tabs.Trigger>
                        {/each}
                    </Tabs.List>
                </Tabs.Root>
            {/if}
            <form data-form onsubmit={submit}>
                <Field.Group class="gap-4">
                    {#each form.fields as field (form.action + field.name)}
                        {#if shown(field.showFor)}
                            <FormField {field} kind={values.kind} bind:value={values[field.name]} />
                        {/if}
                    {/each}
                    {#if form.note}<p class="rounded-xl bg-warn-soft px-3 py-2 text-xs text-warn">{form.note}</p>{/if}
                    <Dialog.Footer class="flex-row flex-wrap justify-end">
                        {#if form.series}
                            <Button variant="ghost" class="sm:me-auto" onclick={() => openForm(form!.series!)}>
                                {t('action.editSeries')}
                            </Button>
                        {/if}
                        <Button variant="ghost" data-cancel onclick={close}>{t('form.cancel')}</Button>
                        <Button type="submit" disabled={busy}>{t('form.save')}</Button>
                    </Dialog.Footer>
                </Field.Group>
            </form>
        {/if}
    </Dialog.Content>
</Dialog.Root>
