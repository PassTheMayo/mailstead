'use client';

import { cn } from 'cn';
import { ArrowDownIcon, ArrowUpIcon, EllipsisIcon, ListFilterIcon, PencilIcon, PlusIcon, Trash2Icon, TriangleAlertIcon } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import ErrorCard from '@/components/ErrorCard';
import FilterDialog from '@/components/mail/FilterDialog';
import folderMeta from '@/components/mail/folderMeta';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '@/components/shadcn/item';
import { Skeleton } from '@/components/shadcn/skeleton';
import useConfirm from '@/hooks/useConfirm';
import requestAPI from '@/util/requestAPI';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

// listOf joins items as in a, b or c
function listOf(items, conjunction) {
    if (items.length < 2) return items.join('');

    return `${items.slice(0, -1).join(', ')} ${conjunction} ${items[items.length - 1]}`;
}

// describeConditions sums up which email a filter acts on
function describeConditions({ domains, not_domains, ips, not_ips, subject, not_subject, content, not_content }) {
    const quoted = (texts) => listOf(texts.map((text) => `“${text}”`), 'or');

    return [
        domains.length > 0 ? `From ${listOf(domains, 'or')}` : null,
        not_domains.length > 0 ? `Not from ${listOf(not_domains, 'or')}` : null,
        ips.length > 0 ? `IP ${listOf(ips, 'or')}` : null,
        not_ips.length > 0 ? `IP not ${listOf(not_ips, 'or')}` : null,
        subject.length > 0 ? `Subject has ${quoted(subject)}` : null,
        not_subject.length > 0 ? `Subject has no ${quoted(not_subject)}` : null,
        content.length > 0 ? `Body has ${quoted(content)}` : null,
        not_content.length > 0 ? `Body has no ${quoted(not_content)}` : null
    ].filter(Boolean).join(' · ');
}

// describeActions sums up what a filter does with the email it acts on. Folder is the one it moves email to, which is
// undefined once deleted.
function describeActions(actions, folder) {
    if (actions.reject) return 'Reject';

    return [
        actions.folder_id ? `Move to ${folder ? folderMeta(folder).path : 'a deleted folder'}` : null,
        actions.mark_read ? 'Mark as read' : null,
        actions.stop ? 'Stop processing more filters' : null
    ].filter(Boolean).join(' · ');
}

// FiltersDialog lists a mailbox's filters in the order they run, to create, edit, reorder and delete them
export default function FiltersDialog({ mailbox, onOpenChange }) {
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [creating, setCreating] = useState(false);
    const [editing, setEditing] = useState(null);
    const queryKey = ['mail', mailbox?.id, 'filters'];
    const filters = useQuery({ queryKey, enabled: Boolean(mailbox), throwOnError: false });
    const folders = useQuery({ queryKey: ['mail', mailbox?.id, 'folders'], enabled: Boolean(mailbox), throwOnError: false });

    const reorder = useMutation({
        mutationFn: (ids) => requestAPI(`/api/mail/${mailbox.id}/filters/order`, { method: 'POST', body: { ids } }),
        onError: (error) => toast.error(error.message),
        onSettled: () => queryClient.invalidateQueries({ queryKey })
    });

    // move swaps a filter with the one before or after it, showing the new order straight away
    const move = (index, offset) => {
        const order = [...filters.data];

        [order[index], order[index + offset]] = [order[index + offset], order[index]];

        queryClient.setQueryData(queryKey, order);
        reorder.mutate(order.map((filter) => filter.id));
    };

    const remove = async (filter) => {
        const confirmed = await confirm({
            title: `Delete the ${filter.name} filter?`,
            description: 'New email is no longer filtered by it. Email it already filtered stays where it is.',
            confirmLabel: 'Delete Filter',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/mail/${mailbox.id}/filters/${filter.id}`, { method: 'DELETE' });
            await queryClient.invalidateQueries({ queryKey });

            toast.success(`The ${filter.name} filter was deleted`);
        } catch (error) {
            toast.error(error.message);
        }
    };

    const error = filters.error ?? folders.error;

    return (
        <Dialog open={mailbox !== null} onOpenChange={onOpenChange}>
            <DialogContent className="sm:max-w-2xl">
                <DialogHeader>
                    <DialogTitle>Filters for {mailbox?.address}</DialogTitle>
                    <DialogDescription>
                        New email runs through these filters in order. Each one acts on the email that meets its conditions, until a filter rejects it
                        or stops processing more filters.
                    </DialogDescription>
                </DialogHeader>
                {
                    error
                        ? <ErrorCard error={error} description="The filters could not be loaded." />
                        : !filters.data || !folders.data
                            ? <Skeleton className="h-32" />
                            : filters.data.length > 0
                                ? <div className="-mx-1 flex max-h-[55svh] flex-col gap-2 overflow-y-auto px-1">
                                    {
                                        filters.data.map((filter, index) => {
                                            const folder = folders.data.find((item) => item.id === filter.actions.folder_id);
                                            const folderMissing = !filter.actions.reject && Boolean(filter.actions.folder_id) && !folder;

                                            return (
                                                <Item key={filter.id} variant="outline" size="sm">
                                                    <ItemMedia className="size-6 rounded-full bg-muted text-xs font-medium text-muted-foreground tabular-nums">{index + 1}</ItemMedia>
                                                    <ItemContent className="min-w-0 gap-0.5">
                                                        <ItemTitle className="w-full truncate">{filter.name}</ItemTitle>
                                                        <ItemDescription className="line-clamp-1 text-xs">{describeConditions(filter.conditions)}</ItemDescription>
                                                        <ItemDescription
                                                            className={cn(
                                                                'flex items-center gap-1 text-xs',
                                                                filter.actions.reject ? 'text-destructive' : null,
                                                                folderMissing ? 'text-warning' : null
                                                            )}
                                                        >
                                                            {folderMissing ? <TriangleAlertIcon className="size-3 shrink-0" /> : null}
                                                            <span className="truncate">{describeActions(filter.actions, folder)}</span>
                                                        </ItemDescription>
                                                    </ItemContent>
                                                    <ItemActions className="gap-0.5">
                                                        <Button variant="ghost" size="icon-sm" disabled={index < 1 || reorder.isPending} onClick={() => move(index, -1)} aria-label={`Move ${filter.name} up`}>
                                                            <ArrowUpIcon />
                                                        </Button>
                                                        <Button
                                                            variant="ghost"
                                                            size="icon-sm"
                                                            disabled={index >= filters.data.length - 1 || reorder.isPending}
                                                            onClick={() => move(index, 1)}
                                                            aria-label={`Move ${filter.name} down`}
                                                        >
                                                            <ArrowDownIcon />
                                                        </Button>
                                                        <DropdownMenu>
                                                            <DropdownMenuTrigger asChild>
                                                                <Button variant="ghost" size="icon-sm" aria-label={`Actions for ${filter.name}`}>
                                                                    <EllipsisIcon />
                                                                </Button>
                                                            </DropdownMenuTrigger>
                                                            <DropdownMenuContent align="end" className="w-auto">
                                                                <DropdownMenuItem onClick={() => setEditing(filter)}>
                                                                    <PencilIcon />
                                                                    Edit Filter
                                                                </DropdownMenuItem>
                                                                <DropdownMenuSeparator />
                                                                <DropdownMenuItem variant="destructive" onClick={() => remove(filter)}>
                                                                    <Trash2Icon />
                                                                    Delete Filter
                                                                </DropdownMenuItem>
                                                            </DropdownMenuContent>
                                                        </DropdownMenu>
                                                    </ItemActions>
                                                </Item>
                                            );
                                        })
                                    }
                                </div>
                                : <Empty className="border border-dashed">
                                    <EmptyHeader>
                                        <EmptyMedia variant="icon">
                                            <ListFilterIcon />
                                        </EmptyMedia>
                                        <EmptyTitle>No filters yet</EmptyTitle>
                                        <EmptyDescription>Create a filter to move new email to a folder, mark it read or reject it, by who sends it, where from, its subject or what it says.</EmptyDescription>
                                    </EmptyHeader>
                                </Empty>
                }
                <DialogFooter>
                    <Button variant="outline" onClick={() => onOpenChange(false)}>Close</Button>
                    <Button onClick={() => setCreating(true)} disabled={!filters.data || !folders.data}>
                        <PlusIcon data-icon="inline-start" />
                        Create Filter
                    </Button>
                </DialogFooter>
                <FilterDialog mailbox={mailbox} folders={folders.data ?? []} open={creating} onOpenChange={setCreating} />
                <FilterDialog mailbox={mailbox} folders={folders.data ?? []} filter={editing} open={editing !== null} onOpenChange={(open) => !open && setEditing(null)} />
            </DialogContent>
        </Dialog>
    );
}