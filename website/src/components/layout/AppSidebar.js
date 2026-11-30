'use client';

import { cn } from 'cn';
import { GlobeIcon, InboxIcon, LayoutDashboardIcon, ScrollTextIcon, SendIcon, SettingsIcon } from 'lucide-react';
import Link from 'next/link';
import { usePathname, useSearchParams } from 'next/navigation';
import { Suspense, useState } from 'react';
import Logo from '@/components/Logo';
import NavigationIndicator from '@/components/NavigationIndicator';
import UserMenu from '@/components/layout/UserMenu';
import { Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarGroupContent, SidebarGroupLabel, SidebarHeader, SidebarMenu, SidebarMenuBadge, SidebarMenuButton, SidebarMenuItem, SidebarMenuSub, SidebarMenuSubButton, SidebarMenuSubItem, SidebarRail } from '@/components/shadcn/sidebar';
import useNavigationIndicator from '@/hooks/useNavigationIndicator';
import useSession from '@/hooks/useSession';
import domainLink from '@/util/domainLink';
import userName from '@/util/userName';
import { useQuery } from '@tanstack/react-query';

const navigation = [
    { title: 'Overview', href: '/', icon: LayoutDashboardIcon },
    { title: 'Domains', href: '/domains', icon: GlobeIcon, active: ['/domains', '/domain'] },
    { title: 'Webmail', href: '/mail', icon: InboxIcon }
];

const operations = [
    { title: 'Queue', href: '/queue', icon: SendIcon },
    { title: 'Mail log', href: '/logs', icon: ScrollTextIcon },
    { title: 'Settings', href: '/settings', icon: SettingsIcon }
];

const MENU_BUTTON_CLASS_NAME = 'h-9 rounded-lg px-2.5 font-medium text-muted-foreground transition-[color,background-color,box-shadow] hover:bg-sidebar-accent/70 hover:text-sidebar-accent-foreground data-active:text-foreground data-active:[&>svg]:text-primary';

// The current page is raised out of the sidebar as a card. The card is drawn by the indicator that slides between pages,
// or by the current page's button until the indicator is first placed.
const INDICATOR_CLASS_NAME = 'rounded-lg bg-card shadow-card ring-1 ring-sidebar-border';
const ACTIVE_CARD_CLASS_NAME = 'data-active:bg-card data-active:shadow-card data-active:ring-1 data-active:ring-sidebar-border data-active:hover:bg-card';
const ACTIVE_CLEAR_CLASS_NAME = 'data-active:bg-transparent data-active:hover:bg-transparent';

const GROUP_LABEL_CLASS_NAME = 'gap-3 px-2.5 text-sidebar-foreground/50 after:h-px after:flex-1 after:bg-sidebar-border';

const BADGE_CLASS_NAME = 'top-2! mr-1 h-5 min-w-5 justify-center rounded-full bg-destructive px-1.5 text-[11px] font-semibold text-white! shadow-sm';

function isActive(pathname, item) {
    const prefixes = item.active ?? [item.href];

    return prefixes.some((prefix) => prefix === '/' ? pathname === '/' : pathname === prefix || pathname.startsWith(`${prefix}/`));
}

// DomainLinks lists the domains under Domains, for getting to one quickly
function DomainLinks() {
    const pathname = usePathname();
    const searchParams = useSearchParams();
    const domains = useQuery({ queryKey: ['domains'], throwOnError: false });

    if (!domains.data?.length) return null;

    return (
        <SidebarMenuSub>
            {
                domains.data.map((domain) => (
                    <SidebarMenuSubItem key={domain.id}>
                        <SidebarMenuSubButton asChild isActive={pathname.startsWith('/domain') && searchParams.get('id') === domain.id}>
                            <Link href={domainLink(domain)}>
                                <span className={domain.verified_at ? 'size-1.5 shrink-0 rounded-full bg-success' : 'size-1.5 shrink-0 rounded-full bg-warning'} />
                                <span className="truncate">{domain.name}</span>
                            </Link>
                        </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                ))
            }
        </SidebarMenuSub>
    );
}

export default function AppSidebar() {
    const pathname = usePathname();
    const session = useSession();
    const overview = useQuery({ queryKey: ['overview'], throwOnError: false, refetchInterval: 30000 });
    const [container, setContainer] = useState(null);
    const indicator = useNavigationIndicator(container, pathname);

    const renderItem = (item) => {
        const active = isActive(pathname, item);

        return (
            <SidebarMenuItem key={item.href}>
                <SidebarMenuButton
                    asChild
                    isActive={active}
                    tooltip={item.title}
                    className={cn(MENU_BUTTON_CLASS_NAME, indicator ? ACTIVE_CLEAR_CLASS_NAME : ACTIVE_CARD_CLASS_NAME)}
                >
                    <Link href={item.href} aria-current={active ? 'page' : undefined}>
                        <item.icon />
                        <span>{item.title}</span>
                    </Link>
                </SidebarMenuButton>
                {
                    item.href === '/queue' && overview.data?.counts.failed > 0
                        ? <SidebarMenuBadge className={BADGE_CLASS_NAME}>{overview.data.counts.failed.toLocaleString()}</SidebarMenuBadge>
                        : null
                }
                {
                    item.href === '/domains'
                        ? <Suspense fallback={null}><DomainLinks /></Suspense>
                        : null
                }
            </SidebarMenuItem>
        );
    };

    return (
        <Sidebar collapsible="icon" variant="inset">
            <SidebarHeader>
                <Link href="/" className="flex h-10 items-center px-1 group-data-[collapsible=icon]:px-0">
                    <Logo className="group-data-[collapsible=icon]:[&>span]:hidden" />
                </Link>
            </SidebarHeader>
            <SidebarContent ref={setContainer} className="relative">
                <NavigationIndicator indicator={indicator} className={INDICATOR_CLASS_NAME} />
                <SidebarGroup>
                    <SidebarGroupLabel className={GROUP_LABEL_CLASS_NAME}>Mail</SidebarGroupLabel>
                    <SidebarGroupContent>
                        <SidebarMenu className="gap-1">
                            {navigation.map(renderItem)}
                        </SidebarMenu>
                    </SidebarGroupContent>
                </SidebarGroup>
                <SidebarGroup>
                    <SidebarGroupLabel className={GROUP_LABEL_CLASS_NAME}>Server</SidebarGroupLabel>
                    <SidebarGroupContent>
                        <SidebarMenu className="gap-1">
                            {operations.map(renderItem)}
                        </SidebarMenu>
                    </SidebarGroupContent>
                </SidebarGroup>
            </SidebarContent>
            <SidebarFooter>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <UserMenu name={userName(session.data?.user)} detail="Administrator" />
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarFooter>
            <SidebarRail />
        </Sidebar>
    );
}