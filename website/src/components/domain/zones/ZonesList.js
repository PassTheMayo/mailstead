'use client';

import { CircleCheckIcon, EllipsisIcon, PencilIcon, PlusIcon, Trash2Icon, TriangleAlertIcon } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import SearchInput from '@/components/SearchInput';
import TableContainer from '@/components/TableContainer';
import ZoneDialog from '@/components/domain/zones/ZoneDialog';
import { Button } from '@/components/shadcn/button';
import { Card, CardContent } from '@/components/shadcn/card';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/shadcn/tooltip';
import useConfirm from '@/hooks/useConfirm';
import useDomain from '@/hooks/useDomain';
import pluralize from '@/util/pluralize';
import requestAPI from '@/util/requestAPI';
import { useQuery, useQueryClient } from '@tanstack/react-query';

// addressProblems are what stops a zone's address from sending email others trust
function addressProblems(address, hostname) {
    const problems = [];

    if (!address.local) problems.push('This server does not have this address, so email cannot leave from it.');

    if (address.reverse_dns.length < 1) {
        problems.push(`It has no reverse DNS. Ask your hosting provider to point it to ${hostname}.`);
    } else if (!address.matches) {
        problems.push(`Its reverse DNS points to ${address.reverse_dns.join(', ')}, not ${hostname}.`);
    }

    return problems;
}

// ZoneAddress is one of a zone's addresses, marked ready or with what is wrong with it
function ZoneAddress({ address, hostname }) {
    const problems = addressProblems(address, hostname);

    return (
        <Tooltip>
            <TooltipTrigger asChild>
                <div className="flex w-fit items-center gap-1.5 font-mono text-xs">
                    {
                        problems.length > 0
                            ? <TriangleAlertIcon className="size-3.5 shrink-0 text-warning" />
                            : <CircleCheckIcon className="size-3.5 shrink-0 text-success" />
                    }
                    {address.address}
                </div>
            </TooltipTrigger>
            <TooltipContent className="max-w-xs">{problems.length > 0 ? problems.join(' ') : `Ready: on this server, with reverse DNS pointing to ${hostname}.`}</TooltipContent>
        </Tooltip>
    );
}

export default function ZonesList() {
    const { id } = useDomain();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [search, setSearch] = useState('');
    const [creating, setCreating] = useState(false);
    const [editing, setEditing] = useState(null);
    const zones = useQuery({ queryKey: ['domains', id, 'zones'], throwOnError: true });

    const remove = async (zone) => {
        const confirmed = await confirm({
            title: `Delete the ${zone.name} zone?`,
            description: zone.mailboxes > 0
                ? `Its ${pluralize(zone.mailboxes, 'mailbox', 'mailboxes')} send from the server's own address from then on.`
                : 'No mailboxes send from it.',
            confirmLabel: 'Delete',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/zones/${zone.id}`, { method: 'DELETE' });
            await queryClient.invalidateQueries({ queryKey: ['domains'] });

            toast.success(`The ${zone.name} zone was deleted`);
        } catch (error) {
            toast.error(error.message);
        }
    };

    // The server's own addresses are searched along with the zones, so a search can find the row they are listed in
    const query = search.trim().toLowerCase();
    const server = zones.data?.server;
    const showServer = server ? ['Server default', server.hostname, server.ipv4, server.ipv6].join(' ').toLowerCase().includes(query) : false;
    const filtered = (zones.data?.zones ?? []).filter((zone) => [zone.name, zone.hostname, ...zone.addresses.map((address) => address.address)].join(' ').toLowerCase().includes(query));

    return (
        <Card>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                    <SearchInput value={search} onChange={setSearch} placeholder="Search zones" />
                    <Button className="w-full md:w-auto" onClick={() => setCreating(true)}>
                        <PlusIcon data-icon="inline-start" />
                        Create Zone
                    </Button>
                </div>
                {
                    !zones.data
                        ? <Skeleton className="h-40" />
                        : showServer || filtered.length > 0
                            ? <>
                                <TableContainer>
                                    <Table>
                                        <TableHeader className="bg-muted/50">
                                            <TableRow>
                                                <TableHead>Zone</TableHead>
                                                <TableHead>Addresses</TableHead>
                                                <TableHead className="hidden text-right md:table-cell">Mailboxes</TableHead>
                                                <TableHead className="w-12" />
                                            </TableRow>
                                        </TableHeader>
                                        <TableBody>
                                            {
                                                showServer
                                                    ? <TableRow>
                                                        <TableCell>
                                                            <div className="font-medium">Server default</div>
                                                            <div className="text-xs text-muted-foreground">{server.hostname}</div>
                                                        </TableCell>
                                                        <TableCell>
                                                            <div className="flex flex-col gap-0.5 font-mono text-xs">
                                                                <span>{server.ipv4}</span>
                                                                {server.ipv6 ? <span>{server.ipv6}</span> : null}
                                                            </div>
                                                        </TableCell>
                                                        <TableCell className="hidden text-right tabular-nums md:table-cell">{server.mailboxes.toLocaleString()}</TableCell>
                                                        <TableCell />
                                                    </TableRow>
                                                    : null
                                            }
                                            {
                                                filtered.map((zone) => (
                                                    <TableRow key={zone.id}>
                                                        <TableCell>
                                                            <div className="font-medium">{zone.name}</div>
                                                            <div className="text-xs text-muted-foreground">{zone.hostname}</div>
                                                        </TableCell>
                                                        <TableCell>
                                                            <div className="flex flex-col gap-0.5">
                                                                {zone.addresses.map((address) => <ZoneAddress key={address.address} address={address} hostname={zone.hostname} />)}
                                                            </div>
                                                        </TableCell>
                                                        <TableCell className="hidden text-right tabular-nums md:table-cell">{zone.mailboxes.toLocaleString()}</TableCell>
                                                        <TableCell>
                                                            <DropdownMenu>
                                                                <DropdownMenuTrigger asChild>
                                                                    <Button variant="ghost" size="icon-sm" aria-label={`Actions for ${zone.name}`}>
                                                                        <EllipsisIcon />
                                                                    </Button>
                                                                </DropdownMenuTrigger>
                                                                <DropdownMenuContent align="end" className="w-auto">
                                                                    <DropdownMenuItem onClick={() => setEditing(zone)}>
                                                                        <PencilIcon />
                                                                        Edit Zone
                                                                    </DropdownMenuItem>
                                                                    <DropdownMenuSeparator />
                                                                    <DropdownMenuItem variant="destructive" onClick={() => remove(zone)}>
                                                                        <Trash2Icon />
                                                                        Delete Zone
                                                                    </DropdownMenuItem>
                                                                </DropdownMenuContent>
                                                            </DropdownMenu>
                                                        </TableCell>
                                                    </TableRow>
                                                ))
                                            }
                                        </TableBody>
                                    </Table>
                                </TableContainer>
                                {
                                    zones.data.zones.length < 1
                                        ? <Empty className="border border-dashed">
                                            <EmptyHeader>
                                                <EmptyTitle>No zones yet</EmptyTitle>
                                                <EmptyDescription>Create a zone with another address of this server, then choose it for the mailboxes that should send from it.</EmptyDescription>
                                            </EmptyHeader>
                                        </Empty>
                                        : null
                                }
                            </>
                            : <Empty className="border border-dashed">
                                <EmptyHeader>
                                    <EmptyTitle>No matching zones</EmptyTitle>
                                    <EmptyDescription>No zone matches your search.</EmptyDescription>
                                </EmptyHeader>
                            </Empty>
                }
            </CardContent>
            <ZoneDialog open={creating} onOpenChange={setCreating} />
            <ZoneDialog zone={editing} open={editing !== null} onOpenChange={(open) => !open && setEditing(null)} />
        </Card>
    );
}