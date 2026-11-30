'use client';

import { ChevronLeftIcon, ChevronRightIcon, InboxIcon, MenuIcon, RefreshCwIcon } from 'lucide-react';
import { useDeferredValue, useState } from 'react';
import SearchInput from '@/components/SearchInput';
import MessageListItem from '@/components/mail/MessageListItem';
import folderMeta from '@/components/mail/folderMeta';
import { Button } from '@/components/shadcn/button';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import useMailParams from '@/hooks/useMailParams';
import { keepPreviousData, useQuery } from '@tanstack/react-query';

export default function MessageList({ folder, onOpenFolders }) {
    const { mailboxID, messageID, navigate } = useMailParams();
    const [search, setSearch] = useState('');
    const [page, setPage] = useState(1);
    const deferredSearch = useDeferredValue(search.trim());

    const messages = useQuery({
        queryKey: ['mail', mailboxID, 'messages', { folder: folder?.id, page, search: deferredSearch }],
        enabled: Boolean(folder),
        placeholderData: keepPreviousData,
        refetchInterval: 20000,
        throwOnError: true
    });

    const pages = messages.data ? Math.max(1, Math.ceil(messages.data.total / messages.data.page_size)) : 1;
    const showRecipients = folder?.special_use === '\\Sent' || folder?.special_use === '\\Drafts';

    return (
        <div className="flex h-full min-h-0 flex-col">
            <div className="flex flex-col gap-3 border-b p-4">
                <div className="flex items-center gap-2">
                    <Button variant="ghost" size="icon-sm" className="-ml-1 lg:hidden" onClick={onOpenFolders} aria-label="Folders">
                        <MenuIcon />
                    </Button>
                    <h2 className="min-w-0 flex-1 truncate text-lg font-semibold tracking-tight">{folder ? folderMeta(folder).label : 'Mail'}</h2>
                    <Button variant="ghost" size="icon-sm" onClick={() => messages.refetch()} aria-label="Refresh" disabled={messages.isFetching}>
                        <RefreshCwIcon className={messages.isFetching ? 'animate-spin' : ''} />
                    </Button>
                </div>
                <SearchInput value={search} onChange={(value) => { setSearch(value); setPage(1); }} placeholder="Search this folder" className="md:max-w-none" />
            </div>
            <div className="min-h-0 flex-1 overflow-y-auto">
                {
                    !messages.data
                        ? <div className="flex flex-col">
                            {[0, 1, 2, 3, 4].map((index) => <Skeleton key={index} className="m-3 h-14" />)}
                        </div>
                        : messages.data.items.length > 0
                            ? messages.data.items.map((message) => (
                                <MessageListItem
                                    key={message.id}
                                    message={message}
                                    active={message.id === messageID}
                                    showRecipients={showRecipients}
                                    onClick={() => navigate({ message: message.id })}
                                />
                            ))
                            : <Empty className="h-full">
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <InboxIcon />
                                    </EmptyMedia>
                                    <EmptyTitle>{deferredSearch ? 'Nothing found' : 'No email here'}</EmptyTitle>
                                    <EmptyDescription>{deferredSearch ? 'No email in this folder matches your search.' : 'This folder is empty.'}</EmptyDescription>
                                </EmptyHeader>
                            </Empty>
                }
            </div>
            {
                messages.data && pages > 1
                    ? <div className="flex items-center justify-between gap-2 border-t px-4 py-2 text-xs text-muted-foreground">
                        <span>{((page - 1) * messages.data.page_size + 1).toLocaleString()}–{Math.min(page * messages.data.page_size, messages.data.total).toLocaleString()} of {messages.data.total.toLocaleString()}</span>
                        <div className="flex gap-1">
                            <Button variant="ghost" size="icon-sm" disabled={page <= 1} onClick={() => setPage(page - 1)} aria-label="Newer">
                                <ChevronLeftIcon />
                            </Button>
                            <Button variant="ghost" size="icon-sm" disabled={page >= pages} onClick={() => setPage(page + 1)} aria-label="Older">
                                <ChevronRightIcon />
                            </Button>
                        </div>
                    </div>
                    : null
            }
        </div>
    );
}