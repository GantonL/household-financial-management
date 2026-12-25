<script lang="ts">
    import { page } from '@inertiajs/svelte';
    import BarChart3 from '@lucide/svelte/icons/bar-chart-3';
    import CalendarDays from '@lucide/svelte/icons/calendar-days';
    import ChevronDown from '@lucide/svelte/icons/chevron-down';
    import Repeat from '@lucide/svelte/icons/repeat';
    import Settings from '@lucide/svelte/icons/settings';
    import TrendingUp from '@lucide/svelte/icons/trending-up';
    import Wallet from '@lucide/svelte/icons/wallet';
    import * as Collapsible from '$components/ui/collapsible';
    import * as Sidebar from '$components/ui/sidebar';
    import { t } from '$lib/i18n';
    import { inPlace } from '$lib/visit';

    const sidebar = Sidebar.useSidebar();
    const path = $derived(page.url.split('?')[0]);
    let expandedOpen = $state(true);
    // The icon rail has no group toggle, so cash flow icons stay visible there.
    const cashflowOpen = $derived(sidebar.state === 'collapsed' || expandedOpen);

    const cashflow = [
        { href: '/', key: 'nav.month', Icon: CalendarDays },
        { href: '/year', key: 'nav.year', Icon: BarChart3 },
        { href: '/forecast', key: 'nav.forecast', Icon: TrendingUp },
        { href: '/recurring', key: 'nav.recurring', Icon: Repeat },
    ];
</script>

<Sidebar.Root side="left" collapsible="icon">
    <Sidebar.Content>
        <Sidebar.Group>
            <Collapsible.Root open={cashflowOpen} onOpenChange={(open) => (expandedOpen = open)}>
                <Sidebar.GroupLabel class="h-auto p-0 group-data-[collapsible=icon]:mt-0">
                    <Collapsible.Trigger
                        class="flex w-full cursor-pointer items-center gap-2 rounded-md px-2 py-2 text-xs font-semibold group-data-[collapsible=icon]:hidden"
                        aria-label={t('nav.cashflow')}
                    >
                        <Wallet class="size-4 shrink-0" />
                        <span class="flex-1 text-start">{t('nav.cashflow')}</span>
                        <ChevronDown class={['size-4 shrink-0 transition-transform duration-200', cashflowOpen && 'rotate-180']} />
                    </Collapsible.Trigger>
                </Sidebar.GroupLabel>
                <Collapsible.Content>
                    <Sidebar.GroupContent class="pt-1">
                        <Sidebar.Menu>
                            {#each cashflow as item (item.href)}
                                <Sidebar.MenuItem>
                                    <Sidebar.MenuButton
                                        isActive={path === item.href}
                                        tooltipContent={t(item.key)}
                                        class="cursor-pointer"
                                    >
                                        {#snippet child({ props })}
                                            <a
                                                href={item.href}
                                                {...props}
                                                aria-current={path === item.href ? 'page' : undefined}
                                                onclick={() => sidebar.setOpenMobile(false)}
                                                {@attach inPlace}
                                            >
                                                <item.Icon />
                                                <span class="group-data-[collapsible=icon]:hidden">{t(item.key)}</span>
                                            </a>
                                        {/snippet}
                                    </Sidebar.MenuButton>
                                </Sidebar.MenuItem>
                            {/each}
                        </Sidebar.Menu>
                    </Sidebar.GroupContent>
                </Collapsible.Content>
            </Collapsible.Root>
        </Sidebar.Group>

        <Sidebar.Separator />

        <Sidebar.Group>
            <Sidebar.Menu>
                <Sidebar.MenuItem>
                    <Sidebar.MenuButton
                        isActive={path === '/settings'}
                        tooltipContent={t('nav.settings')}
                        class="cursor-pointer"
                    >
                        {#snippet child({ props })}
                            <a
                                href="/settings"
                                {...props}
                                aria-current={path === '/settings' ? 'page' : undefined}
                                onclick={() => sidebar.setOpenMobile(false)}
                                {@attach inPlace}
                            >
                                <Settings />
                                <span class="group-data-[collapsible=icon]:hidden">{t('nav.settings')}</span>
                            </a>
                        {/snippet}
                    </Sidebar.MenuButton>
                </Sidebar.MenuItem>
            </Sidebar.Menu>
        </Sidebar.Group>
    </Sidebar.Content>
</Sidebar.Root>
