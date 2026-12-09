'use client';

import { ChevronLeftIcon, ChevronRightIcon, InboxIcon, MenuIcon, RefreshCwIcon, XIcon } from 'lucide-react';
import { useDeferredValue, useEffect, useRef, useState } from 'react';
import SearchInput from '@/components/SearchInput';
import MessageListItem from '@/components/mail/MessageListItem';
import MessageSelectionActions from '@/components/mail/MessageSelectionActions';
import folderMeta from '@/components/mail/folderMeta';
import { Button } from '@/components/shadcn/button';
import { Checkbox } from '@/components/shadcn/checkbox';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import useMailParams from '@/hooks/useMailParams';
import pluralize from '@/util/pluralize';
import { keepPreviousData, useQuery } from '@tanstack/react-query';

export default function MessageList({
    folder,
    folders,
    selected,
    onSelectedChange,
    onOpenFolders
}) {
    const { mailboxID, messageID, navigate } = useMailParams();
    const [search, setSearch] = useState('');
    const [page, setPage] = useState(1);
    const deferredSearch = useDeferredValue(search.trim());
    const anchor = useRef(null);

    const messages = useQuery({
        queryKey: ['mail', mailboxID, 'messages', { folder: folder?.id, page, search: deferredSearch }],
        enabled: Boolean(folder),
        placeholderData: keepPreviousData,
        refetchInterval: 20000,
        throwOnError: true
    });

    const items = messages.data?.items ?? [];
    const selecting = selected.length > 0;
    const allSelected = items.length > 0 && items.every((message) => selected.includes(message.id));
    const title = selecting ? `${pluralize(selected.length, 'email')} selected` : folder ? folderMeta(folder).label : 'Mail';
    const pages = messages.data ? Math.max(1, Math.ceil(messages.data.total / messages.data.page_size)) : 1;
    const showRecipients = folder?.special_use === '\\Sent' || folder?.special_use === '\\Drafts';

    // Emails that leave the list, such as for another page or a search, or when another app moves them, leave the
    // selection too
    useEffect(() => {
        if (!messages.data) return;

        const kept = selected.filter((id) => messages.data.items.some((message) => message.id === id));

        if (kept.length < selected.length) onSelectedChange(kept);
    }, [messages.data]);

    // When a later page loses its emails, such as when all of them are moved at once, go back to the last page with any
    useEffect(() => {
        if (messages.data && page > pages) setPage(pages);
    }, [messages.data]);

    // check selects an email or takes it out of the selection, and with Shift does the same to every email between it
    // and the one checked last
    const check = (message, event) => {
        const ids = items.map((item) => item.id);
        const from = ids.indexOf(anchor.current);
        const to = ids.indexOf(message.id);
        const changed = event.shiftKey && from >= 0 ? ids.slice(Math.min(from, to), Math.max(from, to) + 1) : [message.id];

        onSelectedChange(selected.includes(message.id) ? selected.filter((id) => !changed.includes(id)) : [...new Set([...selected, ...changed])]);
        anchor.current = message.id;
    };

    // Clicking an email opens it in place of any selection, or with Shift, Ctrl or Cmd held checks it like its checkbox
    const click = (message, event) => {
        if (event.shiftKey || event.ctrlKey || event.metaKey) {
            check(message, event);

            return;
        }

        if (selecting) onSelectedChange([]);

        navigate({ message: message.id });
    };

    return (
        <div className="flex h-full min-h-0 flex-col">
            <div className="flex flex-col gap-3 border-b p-4">
                <div className="flex items-center gap-2">
                    <Button variant="ghost" size="icon-sm" className="-ml-1 lg:hidden" onClick={onOpenFolders} aria-label="Folders">
                        <MenuIcon />
                    </Button>
                    <Checkbox
                        checked={allSelected}
                        onCheckedChange={(checked) => onSelectedChange(checked ? items.map((message) => message.id) : [])}
                        disabled={items.length < 1}
                        className="mr-1"
                        aria-label="Select every email on this page"
                    />
                    <h2 className="min-w-0 flex-1 truncate text-lg font-bold tracking-tight">{title}</h2>
                    {
                        selecting
                            ? <Button variant="ghost" size="icon-sm" onClick={() => onSelectedChange([])} aria-label="Clear selection">
                                <XIcon />
                            </Button>
                            : <Button variant="ghost" size="icon-sm" onClick={() => messages.refetch()} aria-label="Refresh" disabled={messages.isFetching}>
                                <RefreshCwIcon className={messages.isFetching ? 'animate-spin' : ''} />
                            </Button>
                    }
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
                            ? messages.data.items.map((message) => {
                                const checked = selected.includes(message.id);

                                return (
                                    <MessageListItem
                                        key={message.id}
                                        message={message}
                                        active={selecting ? checked : message.id === messageID}
                                        checked={checked}
                                        showRecipients={showRecipients}
                                        onClick={(event) => click(message, event)}
                                        onCheck={(event) => check(message, event)}
                                    />
                                );
                            })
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
                selecting
                    ? <div className="grid grid-cols-2 gap-2 border-t px-4 py-2 lg:hidden">
                        <MessageSelectionActions folders={folders} selected={selected} onDone={() => onSelectedChange([])} />
                    </div>
                    : null
            }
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