'use client';

import { ChevronsUpDownIcon, UserCogIcon } from 'lucide-react';
import Link from 'next/link';
import UserAvatar from '@/components/layout/UserAvatar';
import UserMenuContent from '@/components/layout/UserMenuContent';
import { DropdownMenu, DropdownMenuItem, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { SidebarMenuButton } from '@/components/shadcn/sidebar';

// UserMenu shows the signed-in administrator at the bottom of the dashboard sidebar
export default function UserMenu({ name, detail }) {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <SidebarMenuButton size="lg" className="data-[state=open]:bg-sidebar-accent">
                    <UserAvatar name={name} />
                    <div className="grid flex-1 text-left text-sm leading-tight">
                        <span className="truncate font-medium">{name}</span>
                        <span className="truncate text-xs text-muted-foreground">{detail}</span>
                    </div>
                    <ChevronsUpDownIcon className="ml-auto size-4 text-muted-foreground" />
                </SidebarMenuButton>
            </DropdownMenuTrigger>
            <UserMenuContent name={name}>
                <DropdownMenuItem asChild>
                    <Link href="/account">
                        <UserCogIcon />
                        Account settings
                    </Link>
                </DropdownMenuItem>
            </UserMenuContent>
        </DropdownMenu>
    );
}