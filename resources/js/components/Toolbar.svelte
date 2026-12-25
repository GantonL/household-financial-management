<script lang="ts">
    import { Input } from '$components/ui/input';
    import * as NativeSelect from '$components/ui/native-select';
    import type { Filter } from '../lib/types';
    import { setQuery } from '../lib/visit';

    let { filters }: { filters: Filter[] } = $props();

    let timer: ReturnType<typeof setTimeout>;
    function search(name: string, value: string) {
        clearTimeout(timer);
        timer = setTimeout(() => setQuery({ [name]: value }), 300);
    }
</script>

<div class="mb-3 flex flex-wrap gap-2">
    {#each filters as filter (filter.name)}
        {#if filter.options}
            <NativeSelect.Root
                id="filter-{filter.name}"
                aria-label={filter.label}
                class="cursor-pointer"
                value={filter.value}
                onchange={(e) => setQuery({ [filter.name]: e.currentTarget.value })}
            >
                {#each filter.options as option (option.value)}
                    <NativeSelect.Option value={option.value}>{option.label}</NativeSelect.Option>
                {/each}
            </NativeSelect.Root>
        {:else}
            <Input
                id="search"
                type="search"
                class="min-w-40 flex-1"
                value={filter.value}
                placeholder={filter.label}
                aria-label={filter.label}
                oninput={(e) => search(filter.name, e.currentTarget.value)}
            />
        {/if}
    {/each}
</div>
