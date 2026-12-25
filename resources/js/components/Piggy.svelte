<script lang="ts">
    import { dance, effectsOn } from '../lib/effects';

    let { sleeping = false, class: size = '' }: { sleeping?: boolean; class?: string } = $props();

    let clicks = 0;
    let cool = $state(false);

    function poke() {
        dance();
        if (++clicks === 7 && effectsOn()) cool = true;
    }
</script>

<button type="button" tabindex="-1" aria-hidden="true" onclick={poke}>
    <svg data-piggy viewBox="0 0 64 64" class={['piggy', size, cool && 'cool']}>
        <path d="M14 24 10 8l16 8zM50 24l4-16-16 8z" fill="#f4a9bb"></path>
        <circle cx="32" cy="35" r="23" fill="#ffc7d4"></circle>
        <ellipse cx="32" cy="42" rx="11" ry="8" fill="#f4a9bb"></ellipse>
        <path d="M28 40v4m8-4v4" stroke="#7a3b4c" stroke-width="3" stroke-linecap="round"></path>
        {#if sleeping}
            <path d="M18 30q4 4 8 0m12 0q4 4 8 0" fill="none" stroke="#3b2830" stroke-width="2.5" stroke-linecap="round"></path>
        {:else}
            <path class="shades" d="M15 27h14v5q-7 4-14 0zm20 0h14v5q-7 4-14 0zm-6 1h6v2h-6z" fill="#1f2d26"></path>
            <g fill="#3b2830"><circle cx="22" cy="30" r="3"></circle><circle cx="42" cy="30" r="3"></circle></g>
        {/if}
    </svg>
</button>
