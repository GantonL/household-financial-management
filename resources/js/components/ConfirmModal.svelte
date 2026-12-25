<script lang="ts">
    import * as AlertDialog from '$components/ui/alert-dialog';
    import { dialogs, type Question } from '$lib/dialogs.svelte';
    import { t } from '$lib/i18n';

    // Kept after closing, so the text stays during the exit animation.
    let question = $state<Question | null>(null);

    $effect(() => {
        if (dialogs.question) question = dialogs.question;
    });

    const close = () => (dialogs.question = null);

    function accept() {
        dialogs.question?.run();
        close();
    }
</script>

<AlertDialog.Root open={dialogs.question !== null} onOpenChange={(open) => open || close()}>
    <AlertDialog.Content id="confirm">
        <AlertDialog.Header>
            <AlertDialog.Title>{t('confirm.title')}</AlertDialog.Title>
            <AlertDialog.Description>{question?.text}</AlertDialog.Description>
        </AlertDialog.Header>
        <AlertDialog.Footer class="flex-row justify-end">
            <AlertDialog.Cancel variant="ghost">{t('form.cancel')}</AlertDialog.Cancel>
            <AlertDialog.Action variant={question?.danger ? 'destructive' : 'default'} onclick={accept}>
                {t(question?.danger ? 'action.delete' : 'action.confirm')}
            </AlertDialog.Action>
        </AlertDialog.Footer>
    </AlertDialog.Content>
</AlertDialog.Root>
