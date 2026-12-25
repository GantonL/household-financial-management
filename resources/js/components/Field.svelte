<script lang="ts">
    import type { FormField } from '../lib/types';

    let { field, value = $bindable(), kind }: { field: FormField; value?: string; kind?: string } = $props();

    const options = $derived((field.options ?? []).filter((o) => !o.kind || !kind || o.kind === kind));

    $effect(() => {
        if (field.type === 'select' && value && !options.some((o) => o.value === value)) value = '';
    });
</script>

<label class={['text-sm', field.type === 'checkbox' ? 'flex items-center gap-2' : 'block space-y-1']}>
    {#if field.type === 'checkbox'}
        <input
            type="checkbox"
            name={field.name}
            class="size-4 accent-primary-strong"
            checked={value === '1'}
            onchange={(e) => (value = e.currentTarget.checked ? '1' : '0')}
        />
    {/if}
    <span class="text-muted">{field.label}</span>
    {#if field.type === 'select'}
        <select name={field.name} class="input" required={field.required} bind:value>
            {#each options as option (option.value)}
                <option value={option.value}>{option.label}</option>
            {/each}
        </select>
    {:else if field.type !== 'checkbox'}
        <input
            name={field.name}
            type={field.type}
            class="input"
            required={field.required}
            maxlength={field.type === 'text' ? 100 : undefined}
            step={field.type === 'number' ? 'any' : undefined}
            inputmode={field.type === 'number' ? 'decimal' : undefined}
            dir={field.type === 'number' ? 'ltr' : undefined}
            min={field.min}
            max={field.max}
            value={value ?? ''}
            oninput={(e) => (value = e.currentTarget.value)}
        />
    {/if}
</label>
