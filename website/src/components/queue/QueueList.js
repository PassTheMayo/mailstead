'use client';

import { EllipsisIcon, RotateCwIcon, SendIcon, Trash2Icon } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import Pagination from '@/components/Pagination';
import SegmentedControl from '@/components/SegmentedControl';
import StatusBadge from '@/components/StatusBadge';
import TableContainer from '@/components/TableContainer';
import Timestamp from '@/components/Timestamp';
import { Button } from '@/components/shadcn/button';
import { Card, CardContent } from '@/components/shadcn/card';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useConfirm from '@/hooks/useConfirm';
import requestAPI from '@/util/requestAPI';
import { useQuery, useQueryClient } from '@tanstack/react-query';

const filters = [
    { value: 'all', text: 'All' },
    { value: 'queued', text: 'Waiting' },
    { value: 'failed', text: 'Failed' },
    { value: 'sent', text: 'Sent' }
];

const statuses = {
    queued: { label: 'Waiting', tone: 'info' },
    sending: { label: 'Sending', tone: 'info' },
    sent: { label: 'Sent', tone: 'success' },
    failed: { label: 'Failed', tone: 'danger' }
};

export default function QueueList() {
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [status, setStatus] = useState('all');
    const [page, setPage] = useState(1);
    const queue = useQuery({ queryKey: ['queue', { status: status === 'all' ? '' : status, page }], refetchInterval: 10000, throwOnError: true });

    const refresh = () => Promise.all([
        queryClient.invalidateQueries({ queryKey: ['queue'] }),
        queryClient.invalidateQueries({ queryKey: ['overview'] })
    ]);

    const retry = async (item) => {
        try {
            await requestAPI(`/api/queue/${item.id}/retry`, { method: 'POST' });
            await refresh();

            toast.success(`Trying ${item.to} again now`);
        } catch (error) {
            toast.error(error.message);
        }
    };

    const remove = async (item) => {
        const confirmed = await confirm({
            title: 'Remove this email from the queue?',
            description: `The email to ${item.to} will not be sent.`,
            confirmLabel: 'Remove',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/queue/${item.id}`, { method: 'DELETE' });
            await refresh();
        } catch (error) {
            toast.error(error.message);
        }
    };

    return (
        <Card>
            <CardContent className="flex flex-col gap-4">
                <SegmentedControl
                    label="Status"
                    value={status}
                    options={filters}
                    onChange={(value) => {
                        setStatus(value);
                        setPage(1);
                    }}
                    className="w-full md:w-auto md:self-start"
                />
                {
                    !queue.data
                        ? <Skeleton className="h-48" />
                        : queue.data.items.length > 0
                            ? <>
                                <TableContainer>
                                    <Table>
                                        <TableHeader className="bg-muted/50">
                                            <TableRow>
                                                <TableHead>Recipient</TableHead>
                                                <TableHead className="hidden lg:table-cell">From</TableHead>
                                                <TableHead>Status</TableHead>
                                                <TableHead className="hidden md:table-cell">Attempts</TableHead>
                                                <TableHead className="hidden md:table-cell">Updated</TableHead>
                                                <TableHead className="w-12" />
                                            </TableRow>
                                        </TableHeader>
                                        <TableBody>
                                            {
                                                queue.data.items.map((item) => {
                                                    const badge = statuses[item.status] ?? { label: item.status, tone: 'neutral' };

                                                    return (
                                                        <TableRow key={item.id}>
                                                            <TableCell className="max-w-sm whitespace-normal">
                                                                <div className="font-medium break-all">{item.to}</div>
                                                                <div className="truncate text-xs text-muted-foreground">{item.subject || '(no subject)'}</div>
                                                                {
                                                                    item.last_error && item.status !== 'sent'
                                                                        ? <div className="mt-1 line-clamp-2 text-xs text-destructive" title={item.last_error}>{item.last_error}</div>
                                                                        : null
                                                                }
                                                            </TableCell>
                                                            <TableCell className="hidden text-muted-foreground lg:table-cell">{item.from}</TableCell>
                                                            <TableCell>
                                                                <StatusBadge tone={badge.tone}>{badge.label}</StatusBadge>
                                                                {
                                                                    item.status === 'queued' && item.attempts > 0
                                                                        ? <div className="mt-1 text-xs text-muted-foreground">Next try <Timestamp date={item.next_attempt_at} /></div>
                                                                        : null
                                                                }
                                                            </TableCell>
                                                            <TableCell className="hidden tabular-nums md:table-cell">{item.attempts}</TableCell>
                                                            <TableCell className="hidden text-muted-foreground md:table-cell">
                                                                <Timestamp date={item.updated_at} />
                                                            </TableCell>
                                                            <TableCell>
                                                                {
                                                                    item.status === 'queued' || item.status === 'failed'
                                                                        ? <DropdownMenu>
                                                                            <DropdownMenuTrigger asChild>
                                                                                <Button variant="ghost" size="icon-sm" aria-label="Actions">
                                                                                    <EllipsisIcon />
                                                                                </Button>
                                                                            </DropdownMenuTrigger>
                                                                            <DropdownMenuContent align="end" className="w-auto">
                                                                                <DropdownMenuItem onClick={() => retry(item)}>
                                                                                    <RotateCwIcon />
                                                                                    Try Again Now
                                                                                </DropdownMenuItem>
                                                                                <DropdownMenuItem variant="destructive" onClick={() => remove(item)}>
                                                                                    <Trash2Icon />
                                                                                    Remove
                                                                                </DropdownMenuItem>
                                                                            </DropdownMenuContent>
                                                                        </DropdownMenu>
                                                                        : null
                                                                }
                                                            </TableCell>
                                                        </TableRow>
                                                    );
                                                })
                                            }
                                        </TableBody>
                                    </Table>
                                </TableContainer>
                                <Pagination page={page} pageSize={queue.data.page_size} total={queue.data.total} onChange={setPage} />
                            </>
                            : <Empty className="border border-dashed">
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <SendIcon />
                                    </EmptyMedia>
                                    <EmptyTitle>The queue is empty</EmptyTitle>
                                    <EmptyDescription>Email to other servers waits here until it is delivered. Sent and failed emails stay listed for a week.</EmptyDescription>
                                </EmptyHeader>
                            </Empty>
                }
            </CardContent>
        </Card>
    );
}