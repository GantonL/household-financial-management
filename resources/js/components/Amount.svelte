<script lang="ts">
    import type { Money } from '../lib/types';

    let { money }: { money: Money } = $props();
</script>

<bdi dir="ltr" class={['tabular-nums', money.minor > 0 && 'text-income', money.minor < 0 && 'text-expense']}
    >{money.minor > 0 ? '+' : ''}{money.text}</bdi
>
