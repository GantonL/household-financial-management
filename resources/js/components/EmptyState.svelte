<script lang="ts">
    import Piggy from './Piggy.svelte';

    let { title, body }: { title: string; body: string } = $props();
</script>

<div class="flex flex-col items-center gap-2 py-6 text-center">
    <Piggy sleeping class="size-20 animate-breathe cursor-pointer" />
    <p class="font-semibold">{title}</p>
    <p class="text-sm text-muted">{body}</p>
</div>
