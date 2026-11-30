'use client';

import { ScrollTextIcon } from 'lucide-react';
import { useDeferredValue, useState } from 'react';
import Pagination from '@/components/Pagination';
import SearchInput from '@/components/SearchInput';
import SegmentedControl from '@/components/SegmentedControl';
import TableContainer from '@/components/TableContainer';
import Timestamp from '@/components/Timestamp';
import { DirectionIcon, EventStatusBadge } from '@/components/logs/EventStatusBadge';
import { Card, CardContent } from '@/components/shadcn/card';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import { keepPreviousData, useQuery } from '@tanstack/react-query';

const directions = [
    { value: 'all', text: 'All' },
    { value: 'inbound', text: 'Incoming' },
    { value: 'outbound', text: 'Outgoing' }
];

export default function MailLog() {
    const [search, setSearch] = useState('');
    const [direction, setDirection] = useState('all');
    const [page, setPage] = useState(1);
    const deferredSearch = useDeferredValue(search.trim());

    const events = useQuery({
        queryKey: ['logs', { direction: direction === 'all' ? '' : direction, search: deferredSearch, page }],
        placeholderData: keepPreviousData,
        refetchInterval: 15000,
        throwOnError: true
    });

    return (
        <Card>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                    <SearchInput value={search} onChange={(value) => { setSearch(value); setPage(1); }} placeholder="Search addresses or subjects" />
                    <SegmentedControl
                        label="Direction"
                        value={direction}
                        options={directions}
                        onChange={(value) => {
                            setDirection(value);
                            setPage(1);
                        }}
                        className="w-full md:w-auto"
                    />
                </div>
                {
                    !events.data
                        ? <Skeleton className="h-64" />
                        : events.data.items.length > 0
                            ? <>
                                <TableContainer className={events.isPlaceholderData ? 'opacity-60' : ''}>
                                    <Table>
                                        <TableHeader className="bg-muted/50">
                                            <TableRow>
                                                <TableHead className="w-8" />
                                                <TableHead>Email</TableHead>
                                                <TableHead>Status</TableHead>
                                                <TableHead className="hidden lg:table-cell">Details</TableHead>
                                                <TableHead className="text-right">When</TableHead>
                                            </TableRow>
                                        </TableHeader>
                                        <TableBody>
                                            {
                                                events.data.items.map((event) => (
                                                    <TableRow key={event.id}>
                                                        <TableCell>
                                                            <DirectionIcon direction={event.direction} />
                                                        </TableCell>
                                                        <TableCell className="max-w-xs whitespace-normal">
                                                            <div className="truncate font-medium">{event.subject || '(no subject)'}</div>
                                                            <div className="text-xs break-all text-muted-foreground">{event.from || 'Unknown sender'} → {event.to.join(', ')}</div>
                                                            {event.remote ? <div className="text-xs text-muted-foreground">via {event.remote}</div> : null}
                                                        </TableCell>
                                                        <TableCell>
                                                            <EventStatusBadge status={event.status} />
                                                        </TableCell>
                                                        <TableCell className="hidden max-w-sm text-xs whitespace-normal text-muted-foreground lg:table-cell">{event.detail}</TableCell>
                                                        <TableCell className="text-right text-xs text-muted-foreground">
                                                            <Timestamp date={event.timestamp} />
                                                        </TableCell>
                                                    </TableRow>
                                                ))
                                            }
                                        </TableBody>
                                    </Table>
                                </TableContainer>
                                <Pagination page={page} pageSize={events.data.page_size} total={events.data.total} onChange={setPage} />
                            </>
                            : <Empty className="border border-dashed">
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <ScrollTextIcon />
                                    </EmptyMedia>
                                    <EmptyTitle>{deferredSearch || direction !== 'all' ? 'Nothing matches' : 'No email yet'}</EmptyTitle>
                                    <EmptyDescription>Every email this server receives, rejects, sends or bounces is logged here for 30 days.</EmptyDescription>
                                </EmptyHeader>
                            </Empty>
                }
            </CardContent>
        </Card>
    );
}