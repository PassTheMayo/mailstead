'use client';

import { ArrowLeftIcon, ListFilterIcon, PencilLineIcon } from 'lucide-react';
import Link from 'next/link';
import { useState } from 'react';
import Logo from '@/components/Logo';
import FiltersDialog from '@/components/mail/FiltersDialog';
import FolderList from '@/components/mail/FolderList';
import MailUserMenu from '@/components/mail/MailUserMenu';
import MailboxSelect from '@/components/mail/MailboxSelect';
import { Button } from '@/components/shadcn/button';
import useMailParams from '@/hooks/useMailParams';
import useSession from '@/hooks/useSession';

// MailSidebar holds the mailbox switcher, the Compose button, the folders and the mailbox's filters
export default function MailSidebar({ mailboxes, folders, onCompose, onNavigate = null }) {
    const session = useSession();
    const { mailboxID } = useMailParams();
    const [filtering, setFiltering] = useState(null);
    const isAdmin = session.data?.kind === 'user';
    const mailbox = mailboxes.find((item) => item.id === mailboxID);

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
                        ? <MailboxSelect mailboxes={mailboxes} />
                        : <div className="truncate text-sm font-medium">{mailbox?.address}</div>
                }
                <Button onClick={onCompose} className="w-full">
                    <PencilLineIcon data-icon="inline-start" />
                    Compose
                </Button>
            </div>
            <div className="min-h-0 flex-1 overflow-y-auto">
                <FolderList folders={folders} onSelect={onNavigate} />
            </div>
            <div className="flex flex-col gap-1 px-2">
                {
                    mailbox
                        ? <button
                            type="button"
                            onClick={() => setFiltering(mailbox)}
                            className="flex h-8 items-center gap-2.5 rounded-lg px-2.5 text-sm text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-foreground"
                        >
                            <ListFilterIcon className="size-4" />
                            Filters
                        </button>
                        : null
                }
                <MailUserMenu />
            </div>
            <FiltersDialog mailbox={filtering} onOpenChange={(open) => !open && setFiltering(null)} />
        </div>
    );
}