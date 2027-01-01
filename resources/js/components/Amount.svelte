<script lang="ts">
    import type { Money } from '../lib/types';

    let { money }: { money: Money } = $props();
</script>

<bdi
    dir="ltr"
    class={['whitespace-nowrap tabular-nums', !money.plain && money.minor > 0 && 'text-income', !money.plain && money.minor < 0 && 'text-expense']}
    >{!money.plain && money.minor > 0 ? '+' : ''}{money.text}</bdi
>
