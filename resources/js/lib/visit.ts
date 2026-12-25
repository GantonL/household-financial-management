import { page, router } from '@inertiajs/svelte';

const inPlaceOptions = { preserveState: true, preserveScroll: true };

export const visit = (href: string) => router.visit(href, inPlaceOptions);

/** Keeps a real link, but swaps the page content in place. */
export function inPlace(link: HTMLElement) {
    const click = (e: Event) => {
        const { metaKey, ctrlKey, shiftKey, altKey } = e as MouseEvent;
        if (metaKey || ctrlKey || shiftKey || altKey || !link.hasAttribute('href')) return;
        e.preventDefault();
        visit(link.getAttribute('href')!);
    };
    link.addEventListener('click', click);
    return () => link.removeEventListener('click', click);
}

/** Reloads the current page with some query parameters changed; empty removes one. */
export function setQuery(changes: Record<string, string>) {
    const url = new URL(page.url, location.origin);
    for (const [key, value] of Object.entries(changes)) {
        if (value) url.searchParams.set(key, value);
        else url.searchParams.delete(key);
    }
    router.visit(url.pathname + url.search, { ...inPlaceOptions, replace: true });
}
