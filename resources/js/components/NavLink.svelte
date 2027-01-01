<script module lang="ts">
    import type { Component } from 'svelte';

    export type NavItem = { href: string; key: string; Icon: Component };
</script>

<script lang="ts">
    import * as Sidebar from '$components/ui/sidebar';
    import { t } from '$lib/i18n';
    import { inPlace } from '$lib/visit';

    let { item, active }: { item: NavItem; active: boolean } = $props();

    const sidebar = Sidebar.useSidebar();
</script>

<Sidebar.MenuItem>
    <Sidebar.MenuButton isActive={active} tooltipContent={t(item.key)} class="cursor-pointer">
        {#snippet child({ props })}
            <a
                href={item.href}
                {...props}
                aria-current={active ? 'page' : undefined}
                onclick={() => sidebar.setOpenMobile(false)}
                {@attach inPlace}
            >
                <item.Icon />
                <span class="group-data-[collapsible=icon]:hidden">{t(item.key)}</span>
            </a>
        {/snippet}
    </Sidebar.MenuButton>
</Sidebar.MenuItem>
