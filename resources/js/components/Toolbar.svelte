<script lang="ts">
    import type { Filter } from '../lib/types';
    import { setQuery } from '../lib/visit';

    let { filters }: { filters: Filter[] } = $props();

    let timer: ReturnType<typeof setTimeout>;
    function search(name: string, value: string) {
        clearTimeout(timer);
        timer = setTimeout(() => setQuery({ [name]: value }), 300);
    }
</script>

<div class="mb-3 flex flex-wrap gap-2 text-sm">
    {#each filters as filter (filter.name)}
        {#if filter.options}
            <select
                id="filter-{filter.name}"
                aria-label={filter.label}
                class="input !w-auto cursor-pointer"
                value={filter.value}
                onchange={(e) => setQuery({ [filter.name]: e.currentTarget.value })}
            >
                {#each filter.options as option (option.value)}
                    <option value={option.value}>{option.label}</option>
                {/each}
            </select>
        {:else}
            <input
                id="search"
                type="search"
                class="input min-w-40 flex-1"
                value={filter.value}
                placeholder={filter.label}
                aria-label={filter.label}
                oninput={(e) => search(filter.name, e.currentTarget.value)}
            />
        {/if}
    {/each}
</div>
