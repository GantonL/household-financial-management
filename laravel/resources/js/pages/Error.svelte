<script lang="ts">
    let { error }: { error: { status: number; message: string } } = $props();
</script>

<p class="p-10 text-center text-lg">{error.status} · {error.message}</p>
