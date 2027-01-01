<script lang="ts">
    import { page } from '@inertiajs/svelte';
    import ChevronDown from '@lucide/svelte/icons/chevron-down';
    import type { Component } from 'svelte';
    import * as Collapsible from '$components/ui/collapsible';
    import * as Sidebar from '$components/ui/sidebar';
    import { t } from '$lib/i18n';
    import NavLink, { type NavItem } from './NavLink.svelte';

    let { label, Icon, items }: { label: string; Icon: Component; items: NavItem[] } = $props();

    const sidebar = Sidebar.useSidebar();
    let expandedOpen = $state(true);
    // The icon rail has no group toggle, so its icons stay visible there.
    const open = $derived(sidebar.state === 'collapsed' || expandedOpen);
</script>

<Sidebar.Group>
    <Collapsible.Root {open} onOpenChange={(value) => (expandedOpen = value)}>
        <Sidebar.GroupLabel class="h-auto p-0 group-data-[collapsible=icon]:mt-0">
            <Collapsible.Trigger
                class="flex w-full cursor-pointer items-center gap-2 rounded-md px-2 py-2 text-xs font-semibold group-data-[collapsible=icon]:hidden"
                aria-label={t(label)}
            >
                <Icon class="size-4 shrink-0" />
                <span class="flex-1 text-start">{t(label)}</span>
                <ChevronDown class={['size-4 shrink-0 transition-transform duration-200', open && 'rotate-180']} />
            </Collapsible.Trigger>
        </Sidebar.GroupLabel>
        <Collapsible.Content>
            <Sidebar.GroupContent class="pt-1">
                <Sidebar.Menu>
                    {#each items as item (item.href)}
                        <NavLink {item} active={page.url.split('?')[0] === item.href} />
                    {/each}
                </Sidebar.Menu>
            </Sidebar.GroupContent>
        </Collapsible.Content>
    </Collapsible.Root>
</Sidebar.Group>
