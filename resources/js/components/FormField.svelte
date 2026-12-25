<script lang="ts">
    import { Checkbox } from '$components/ui/checkbox';
    import * as Field from '$components/ui/field';
    import { Input } from '$components/ui/input';
    import * as NativeSelect from '$components/ui/native-select';
    import type { FormField } from '$lib/types';

    let { field, value = $bindable(), kind }: { field: FormField; value?: string; kind?: string } = $props();

    const id = $derived(`field-${field.name}`);
    const options = $derived((field.options ?? []).filter((o) => !o.kind || !kind || o.kind === kind));

    $effect(() => {
        if (field.type === 'select' && value && !options.some((o) => o.value === value)) value = '';
    });
</script>

{#if field.type === 'checkbox'}
    <Field.Field orientation="horizontal">
        <Checkbox {id} name={field.name} checked={value === '1'} onCheckedChange={(on) => (value = on ? '1' : '0')} />
        <Field.Label for={id}>{field.label}</Field.Label>
    </Field.Field>
{:else}
    <Field.Field class="gap-1">
        <Field.Label for={id} class="text-muted-foreground">{field.label}</Field.Label>
        {#if field.type === 'select'}
            <NativeSelect.Root {id} name={field.name} class="w-full" required={field.required} bind:value>
                {#each options as option (option.value)}
                    <NativeSelect.Option value={option.value}>{option.label}</NativeSelect.Option>
                {/each}
            </NativeSelect.Root>
        {:else}
            <Input
                {id}
                name={field.name}
                type={field.type as 'text'}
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
    </Field.Field>
{/if}
