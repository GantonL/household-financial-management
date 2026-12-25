<script lang="ts">
    import * as Empty from '$components/ui/empty';
    import Piggy from './Piggy.svelte';

    let { title, body }: { title: string; body: string } = $props();
</script>

<Empty.Root class="gap-2 py-6">
    <Empty.Header>
        <Empty.Media><Piggy sleeping class="size-20 animate-breathe cursor-pointer" /></Empty.Media>
        <Empty.Title>{title}</Empty.Title>
        <Empty.Description>{body}</Empty.Description>
    </Empty.Header>
</Empty.Root>
