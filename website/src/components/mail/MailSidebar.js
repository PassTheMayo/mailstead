'use client';

import { ArrowLeftIcon, PencilLineIcon } from 'lucide-react';
import Link from 'next/link';
import Logo from '@/components/Logo';
import FolderList from '@/components/mail/FolderList';
import MailUserMenu from '@/components/mail/MailUserMenu';
import { Button } from '@/components/shadcn/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/shadcn/select';
import useMailParams from '@/hooks/useMailParams';
import useSession from '@/hooks/useSession';

// MailSidebar holds the mailbox switcher, the Compose button and the folders
export default function MailSidebar({ mailboxes, folders, onCompose, onNavigate = null }) {
    const session = useSession();
    const { mailboxID, navigate } = useMailParams();
    const isAdmin = session.data?.kind === 'user';

    return (
        <div className="flex h-full flex-col gap-4 py-4">
            <div className="flex flex-col gap-3 px-4">
                {
                    isAdmin
                        ? <Button variant="ghost" size="sm" className="-ml-2 self-start text-muted-foreground" asChild>
                            <Link href="/">
                                <ArrowLeftIcon data-icon="inline-start" />
                                Dashboard
                            </Link>
                        </Button>
                        : <Logo />
                }
                {
                    isAdmin && mailboxes.length > 1
                        ? <Select value={mailboxID ?? ''} onValueChange={(value) => navigate({ mailbox: value, folder: null, message: null })}>
                            <SelectTrigger className="w-full" aria-label="Mailbox">
                                <SelectValue placeholder="Choose a mailbox" />
                            </SelectTrigger>
                            <SelectContent>
                                {mailboxes.map((mailbox) => <SelectItem key={mailbox.id} value={mailbox.id}>{mailbox.address}</SelectItem>)}
                            </SelectContent>
                        </Select>
                        : <div className="truncate text-sm font-medium">{mailboxes.find((mailbox) => mailbox.id === mailboxID)?.address}</div>
                }
                <Button onClick={onCompose} className="w-full">
                    <PencilLineIcon data-icon="inline-start" />
                    Compose
                </Button>
            </div>
            <div className="min-h-0 flex-1 overflow-y-auto">
                <FolderList folders={folders} onSelect={onNavigate} />
            </div>
            <div className="px-2">
                <MailUserMenu />
            </div>
        </div>
    );
}