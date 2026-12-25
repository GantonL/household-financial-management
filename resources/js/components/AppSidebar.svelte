<script lang="ts">
    import { page } from '@inertiajs/svelte';
    import BarChart3 from '@lucide/svelte/icons/bar-chart-3';
    import CalendarDays from '@lucide/svelte/icons/calendar-days';
    import Gem from '@lucide/svelte/icons/gem';
    import Landmark from '@lucide/svelte/icons/landmark';
    import LineChart from '@lucide/svelte/icons/line-chart';
    import PiggyBank from '@lucide/svelte/icons/piggy-bank';
    import Repeat from '@lucide/svelte/icons/repeat';
    import Settings from '@lucide/svelte/icons/settings';
    import TrendingUp from '@lucide/svelte/icons/trending-up';
    import Wallet from '@lucide/svelte/icons/wallet';
    import * as Sidebar from '$components/ui/sidebar';
    import NavGroup from './NavGroup.svelte';
    import NavLink from './NavLink.svelte';

    const groups = [
        {
            label: 'nav.cashflow',
            Icon: Wallet,
            items: [
                { href: '/', key: 'nav.month', Icon: CalendarDays },
                { href: '/year', key: 'nav.year', Icon: BarChart3 },
                { href: '/forecast', key: 'nav.forecast', Icon: TrendingUp },
                { href: '/recurring', key: 'nav.recurring', Icon: Repeat },
            ],
        },
        {
            label: 'nav.wealth',
            Icon: Gem,
            items: [
                { href: '/networth', key: 'nav.networth', Icon: LineChart },
                { href: '/networth/assets', key: 'nav.assets', Icon: Landmark },
                { href: '/networth/holdings', key: 'nav.holdings', Icon: PiggyBank },
            ],
        },
    ];
</script>

<Sidebar.Root side="left" collapsible="icon">
    <Sidebar.Content>
        {#each groups as group (group.label)}
            <NavGroup {...group} />
        {/each}

        <Sidebar.Separator />

        <Sidebar.Group>
            <Sidebar.Menu>
                <NavLink item={{ href: '/settings', key: 'nav.settings', Icon: Settings }} active={page.url.split('?')[0] === '/settings'} />
            </Sidebar.Menu>
        </Sidebar.Group>
    </Sidebar.Content>
</Sidebar.Root>
