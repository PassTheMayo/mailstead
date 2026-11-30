'use client';

import { ChevronsUpDownIcon, KeyRoundIcon, UserCogIcon } from 'lucide-react';
import Link from 'next/link';
import { useState } from 'react';
import ChangePasswordForm from '@/components/auth/ChangePasswordForm';
import UserAvatar from '@/components/layout/UserAvatar';
import UserMenuContent from '@/components/layout/UserMenuContent';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import { DropdownMenu, DropdownMenuItem, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import useSession from '@/hooks/useSession';
import userName from '@/util/userName';

// MailUserMenu shows who is signed in to webmail; mailboxes can change their password from it
export default function MailUserMenu() {
    const session = useSession();
    const [changingPassword, setChangingPassword] = useState(false);
    const name = session.data?.mailbox?.address ?? userName(session.data?.user);

    return (
        <>
            <DropdownMenu>
                <DropdownMenuTrigger asChild>
                    <Button variant="ghost" className="h-12 w-full justify-start gap-2 px-2">
                        <UserAvatar name={session.data?.mailbox?.name || name} />
                        <div className="grid min-w-0 flex-1 text-left text-sm leading-tight">
                            <span className="truncate font-medium">{session.data?.mailbox?.name || name}</span>
                            <span className="truncate text-xs font-normal text-muted-foreground">{session.data?.kind === 'user' ? 'Administrator' : name}</span>
                        </div>
                        <ChevronsUpDownIcon className="ml-auto text-muted-foreground" />
                    </Button>
                </DropdownMenuTrigger>
                <UserMenuContent name={name}>
                    {
                        session.data?.kind === 'mailbox'
                            ? <DropdownMenuItem onClick={() => setChangingPassword(true)}>
                                <KeyRoundIcon />
                                Change password
                            </DropdownMenuItem>
                            : <DropdownMenuItem asChild>
                                <Link href="/account">
                                    <UserCogIcon />
                                    Account settings
                                </Link>
                            </DropdownMenuItem>
                    }
                </UserMenuContent>
            </DropdownMenu>
            <Dialog open={changingPassword} onOpenChange={setChangingPassword}>
                <DialogContent className="sm:max-w-md">
                    <DialogHeader>
                        <DialogTitle>Change your password</DialogTitle>
                        <DialogDescription>Update it in your email apps afterwards too.</DialogDescription>
                    </DialogHeader>
                    <ChangePasswordForm onDone={() => setChangingPassword(false)} />
                </DialogContent>
            </Dialog>
        </>
    );
}