<script lang="ts">
    import { t } from '../lib/i18n';
    import Modal from './Modal.svelte';

    export type Question = { text: string; danger?: boolean; run: () => void };

    let { question = $bindable() }: { question: Question | null } = $props();

    function accept() {
        question?.run();
        question = null;
    }
</script>

<Modal open={question !== null} title={t('confirm.title')} onclose={() => (question = null)}>
    <p class="text-muted">{question?.text}</p>
    <div class="mt-6 flex justify-end gap-2">
        <button type="button" class="btn btn-ghost" onclick={() => (question = null)}>{t('form.cancel')}</button>
        <button type="button" class={['btn', question?.danger ? 'btn-danger' : 'btn-primary']} onclick={accept}>
            {t(question?.danger ? 'action.delete' : 'action.confirm')}
        </button>
    </div>
</Modal>
