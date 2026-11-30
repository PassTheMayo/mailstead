'use client';

import { LogOutIcon, MonitorIcon, MoonIcon, SunIcon } from 'lucide-react';
import { useTheme } from 'next-themes';
import { DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuRadioGroup, DropdownMenuRadioItem, DropdownMenuSeparator, DropdownMenuSub, DropdownMenuSubContent, DropdownMenuSubTrigger } from '@/components/shadcn/dropdown-menu';
import useSignOut from '@/hooks/useSignOut';

// UserMenuContent is the menu of whoever is signed in: their own items, the theme choice and signing out
export default function UserMenuContent({ name, children = null }) {
    const { theme, setTheme } = useTheme();
    const signOut = useSignOut();

    return (
        <DropdownMenuContent className="w-56" side="top" align="start">
            <DropdownMenuLabel className="truncate">{name}</DropdownMenuLabel>
            <DropdownMenuSeparator />
            {children}
            <DropdownMenuSub>
                <DropdownMenuSubTrigger>
                    <SunIcon />
                    Theme
                </DropdownMenuSubTrigger>
                <DropdownMenuSubContent>
                    <DropdownMenuRadioGroup value={theme} onValueChange={setTheme}>
                        <DropdownMenuRadioItem value="light">
                            <SunIcon />
                            Light
                        </DropdownMenuRadioItem>
                        <DropdownMenuRadioItem value="dark">
                            <MoonIcon />
                            Dark
                        </DropdownMenuRadioItem>
                        <DropdownMenuRadioItem value="system">
                            <MonitorIcon />
                            System
                        </DropdownMenuRadioItem>
                    </DropdownMenuRadioGroup>
                </DropdownMenuSubContent>
            </DropdownMenuSub>
            <DropdownMenuSeparator />
            <DropdownMenuItem onClick={signOut}>
                <LogOutIcon />
                Sign out
            </DropdownMenuItem>
        </DropdownMenuContent>
    );
}