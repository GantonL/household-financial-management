<script lang="ts">
    import { dialogs } from '../lib/dialogs.svelte';
    import { t } from '../lib/i18n';
    import Modal from './Modal.svelte';

    const close = () => (dialogs.question = null);

    function accept() {
        dialogs.question?.run();
        close();
    }
</script>

<Modal id="confirm" open={dialogs.question !== null} title={t('confirm.title')} onclose={close}>
    <p class="text-muted">{dialogs.question?.text}</p>
    <div class="mt-6 flex justify-end gap-2">
        <!-- svelte-ignore a11y_autofocus -->
        <button type="button" class="btn btn-ghost" autofocus onclick={close}>{t('form.cancel')}</button>
        <button type="button" class={['btn', dialogs.question?.danger ? 'btn-danger' : 'btn-primary']} onclick={accept}>
            {t(dialogs.question?.danger ? 'action.delete' : 'action.confirm')}
        </button>
    </div>
</Modal>
