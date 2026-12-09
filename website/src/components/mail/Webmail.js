'use client';

import { cn } from 'cn';
import { InboxIcon } from 'lucide-react';
import Link from 'next/link';
import { useEffect, useState } from 'react';
import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import LoadingScreen from '@/components/layout/LoadingScreen';
import ComposeDialog from '@/components/mail/ComposeDialog';
import MailSidebar from '@/components/mail/MailSidebar';
import MessageList from '@/components/mail/MessageList';
import MessageSelection from '@/components/mail/MessageSelection';
import MessageView from '@/components/mail/MessageView';
import { Button } from '@/components/shadcn/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Sheet, SheetContent, SheetTitle } from '@/components/shadcn/sheet';
import useMailParams from '@/hooks/useMailParams';
import useSession from '@/hooks/useSession';
import { useQuery } from '@tanstack/react-query';

export default function Webmail() {
    const session = useSession();
    const { mailboxID, folderID, messageID, navigate } = useMailParams();
    const [draft, setDraft] = useState(null);
    const [foldersOpen, setFoldersOpen] = useState(false);
    const [selection, setSelection] = useState({ folderID: null, ids: [] });

    // With more than one mailbox to switch between, the mailbox switcher shows each one's unread count, kept current
    const mailboxes = useQuery({ queryKey: ['mail', 'mailboxes'], refetchInterval: (query) => query.state.data?.length > 1 ? 20000 : false, throwOnError: true });
    const folders = useQuery({ queryKey: ['mail', mailboxID, 'folders'], enabled: Boolean(mailboxID), refetchInterval: 20000, throwOnError: true });

    // Without a mailbox or folder in the URL, open the first mailbox's inbox
    useEffect(() => {
        if (mailboxes.data?.length > 0 && !mailboxes.data.some((mailbox) => mailbox.id === mailboxID)) {
            navigate({ mailbox: mailboxes.data[0].id, folder: null, message: null }, { replace: true });
        }
    }, [mailboxes.data, mailboxID]);

    useEffect(() => {
        if (folders.data && !folders.data.some((folder) => folder.id === folderID)) {
            navigate({ folder: folders.data.find((folder) => folder.name === 'INBOX')?.id, message: null }, { replace: true });
        }
    }, [folders.data, folderID]);

    if (!mailboxes.data) return <LoadingScreen />;

    if (mailboxes.data.length < 1) {
        return (
            <div className="flex min-h-svh items-center justify-center p-4">
                <Empty>
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <InboxIcon />
                        </EmptyMedia>
                        <EmptyTitle>No mailboxes yet</EmptyTitle>
                        <EmptyDescription>Create a mailbox for one of your domains, then read and send its email here.</EmptyDescription>
                    </EmptyHeader>
                    {
                        session.data?.kind === 'user'
                            ? <EmptyContent>
                                <Button asChild>
                                    <Link href="/domains">Go to Domains</Link>
                                </Button>
                            </EmptyContent>
                            : null
                    }
                </Empty>
            </div>
        );
    }

    const mailbox = mailboxes.data.find((item) => item.id === mailboxID);
    const folder = folders.data?.find((item) => item.id === folderID);

    // The emails checked in the list belong to the folder they were checked in, so every other folder starts with none
    const selected = selection.folderID === folderID ? selection.ids : [];
    const setSelected = (ids) => setSelection({ folderID, ids });

    const sidebar = (onNavigate) => (
        <MailSidebar mailboxes={mailboxes.data} folders={folders.data} onCompose={() => setDraft({ mode: 'new' })} onNavigate={onNavigate} />
    );

    return (
        <div className="flex h-svh overflow-hidden">
            <aside className="hidden w-64 shrink-0 border-r bg-sidebar lg:block">
                {sidebar(null)}
            </aside>
            <Sheet open={foldersOpen} onOpenChange={setFoldersOpen}>
                <SheetContent side="left" className="w-72 bg-sidebar p-0">
                    <SheetTitle className="sr-only">Folders</SheetTitle>
                    {sidebar(() => setFoldersOpen(false))}
                </SheetContent>
            </Sheet>
            <section className={cn('w-full shrink-0 border-r lg:w-96', messageID ? 'hidden lg:block' : 'block')}>
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <MessageList
                        key={folderID}
                        folder={folder}
                        folders={folders.data}
                        selected={selected}
                        onSelectedChange={setSelected}
                        onOpenFolders={() => setFoldersOpen(true)}
                    />
                </ErrorBoundary>
            </section>
            <main className={cn('min-w-0 flex-1', messageID ? 'block' : 'hidden lg:block')}>
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    {
                        selected.length > 0
                            ? <MessageSelection folders={folders.data} selected={selected} onClear={() => setSelected([])} />
                            : <MessageView folders={folders.data} onCompose={setDraft} />
                    }
                </ErrorBoundary>
            </main>
            <ComposeDialog mailbox={mailbox} draft={draft} onClose={() => setDraft(null)} />
        </div>
    );
}