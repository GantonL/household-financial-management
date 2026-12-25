import { page } from '@inertiajs/svelte';

export function t(key: string): string {
    return (page.props.t as Record<string, string>)[key] ?? key;
}
