'use client';

import { EllipsisIcon, ForwardIcon, InboxIcon, KeyRoundIcon, ListFilterIcon, MailIcon, NetworkIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import Link from 'next/link';
import { useState } from 'react';
import { toast } from 'sonner';
import SearchInput from '@/components/SearchInput';
import TableContainer from '@/components/TableContainer';
import Timestamp from '@/components/Timestamp';
import CreateMailboxDialog from '@/components/domain/mailboxes/CreateMailboxDialog';
import EditMailboxDialog from '@/components/domain/mailboxes/EditMailboxDialog';
import MailboxForwardingDialog from '@/components/domain/mailboxes/MailboxForwardingDialog';
import MailboxSMTPAccessDialog from '@/components/domain/mailboxes/MailboxSMTPAccessDialog';
import FiltersDialog from '@/components/mail/FiltersDialog';
import { Button } from '@/components/shadcn/button';
import { Card, CardContent } from '@/components/shadcn/card';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useConfirm from '@/hooks/useConfirm';
import useDomain from '@/hooks/useDomain';
import formatBytes from '@/util/formatBytes';
import requestAPI from '@/util/requestAPI';
import { useQuery, useQueryClient } from '@tanstack/react-query';

export default function MailboxesList() {
    const { id } = useDomain();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [search, setSearch] = useState('');
    const [creating, setCreating] = useState(false);
    const [editing, setEditing] = useState(null);
    const [forwarding, setForwarding] = useState(null);
    const [filtering, setFiltering] = useState(null);
    const [smtpAccess, setSMTPAccess] = useState(null);
    const mailboxes = useQuery({ queryKey: ['domains', id, 'mailboxes'], throwOnError: true });
    const zones = useQuery({ queryKey: ['domains', id, 'zones'], throwOnError: false });
    const zoneList = zones.data?.zones ?? [];

    const remove = async (mailbox) => {
        const confirmed = await confirm({
            title: `Delete ${mailbox.address}?`,
            description: `All of its email (${mailbox.messages.toLocaleString()} messages) is deleted for good, and email to this address bounces from now on.`,
            confirmLabel: 'Delete Mailbox',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/mailboxes/${mailbox.id}`, { method: 'DELETE' });
            await Promise.all([
                queryClient.invalidateQueries({ queryKey: ['domains'] }),
                queryClient.invalidateQueries({ queryKey: ['mail', 'mailboxes'] }),
                queryClient.invalidateQueries({ queryKey: ['overview'] })
            ]);

            toast.success(`${mailbox.address} was deleted`);
        } catch (error) {
            toast.error(error.message);
        }
    };

    const filtered = (mailboxes.data ?? []).filter((mailbox) => `${mailbox.address} ${mailbox.name}`.toLowerCase().includes(search.trim().toLowerCase()));

    return (
        <Card>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                    <SearchInput value={search} onChange={setSearch} placeholder="Search mailboxes" />
                    <Button className="w-full md:w-auto" onClick={() => setCreating(true)}>
                        <PlusIcon data-icon="inline-start" />
                        Create Mailbox
                    </Button>
                </div>
                {
                    !mailboxes.data
                        ? <Skeleton className="h-40" />
                        : filtered.length > 0
                            ? <TableContainer>
                                <Table>
                                    <TableHeader className="bg-muted/50">
                                        <TableRow>
                                            <TableHead>Mailbox</TableHead>
                                            <TableHead className="text-right">Messages</TableHead>
                                            <TableHead className="hidden text-right md:table-cell">Storage</TableHead>
                                            {zoneList.length > 0 ? <TableHead className="hidden md:table-cell">Zone</TableHead> : null}
                                            <TableHead className="hidden md:table-cell">Last sign-in</TableHead>
                                            <TableHead className="w-12" />
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {
                                            filtered.map((mailbox) => (
                                                <TableRow key={mailbox.id}>
                                                    <TableCell>
                                                        <div className="font-medium">{mailbox.address}</div>
                                                        <div className="text-xs text-muted-foreground">{mailbox.name || 'No display name'}</div>
                                                        {
                                                            mailbox.forwarding?.addresses.length > 0
                                                                ? <div className="mt-0.5 flex items-center gap-1 text-xs text-muted-foreground">
                                                                    <ForwardIcon className="size-3 shrink-0" />
                                                                    <span className="truncate">
                                                                        Forwards to {mailbox.forwarding.addresses.join(', ')}{mailbox.forwarding.keep_copy ? '' : ' without keeping a copy'}
                                                                    </span>
                                                                </div>
                                                                : null
                                                        }
                                                        {
                                                            mailbox.smtp_allowed_ips?.length > 0
                                                                ? <div className="mt-0.5 flex items-center gap-1 text-xs text-muted-foreground">
                                                                    <NetworkIcon className="size-3 shrink-0" />
                                                                    <span className="truncate">SMTP only from {mailbox.smtp_allowed_ips.join(', ')}</span>
                                                                </div>
                                                                : null
                                                        }
                                                    </TableCell>
                                                    <TableCell className="text-right tabular-nums">{mailbox.messages.toLocaleString()}</TableCell>
                                                    <TableCell className="hidden text-right tabular-nums md:table-cell">{formatBytes(mailbox.size)}</TableCell>
                                                    {
                                                        zoneList.length > 0
                                                            ? <TableCell className="hidden text-muted-foreground md:table-cell">
                                                                {zoneList.find((zone) => zone.id === mailbox.zone_id)?.name ?? 'Server default'}
                                                            </TableCell>
                                                            : null
                                                    }
                                                    <TableCell className="hidden text-muted-foreground md:table-cell">
                                                        <Timestamp date={mailbox.last_login_at} />
                                                    </TableCell>
                                                    <TableCell>
                                                        <DropdownMenu>
                                                            <DropdownMenuTrigger asChild>
                                                                <Button variant="ghost" size="icon-sm" aria-label={`Actions for ${mailbox.address}`}>
                                                                    <EllipsisIcon />
                                                                </Button>
                                                            </DropdownMenuTrigger>
                                                            <DropdownMenuContent align="end" className="w-auto">
                                                                <DropdownMenuItem asChild>
                                                                    <Link href={`/mail?mailbox=${mailbox.id}`}>
                                                                        <MailIcon />
                                                                        Open in Webmail
                                                                    </Link>
                                                                </DropdownMenuItem>
                                                                <DropdownMenuItem onClick={() => setEditing(mailbox)}>
                                                                    <KeyRoundIcon />
                                                                    Edit or Change Password
                                                                </DropdownMenuItem>
                                                                <DropdownMenuItem onClick={() => setForwarding(mailbox)}>
                                                                    <ForwardIcon />
                                                                    Forwarding
                                                                </DropdownMenuItem>
                                                                <DropdownMenuItem onClick={() => setFiltering(mailbox)}>
                                                                    <ListFilterIcon />
                                                                    Filters
                                                                </DropdownMenuItem>
                                                                <DropdownMenuItem onClick={() => setSMTPAccess(mailbox)}>
                                                                    <NetworkIcon />
                                                                    SMTP Access
                                                                </DropdownMenuItem>
                                                                <DropdownMenuSeparator />
                                                                <DropdownMenuItem variant="destructive" onClick={() => remove(mailbox)}>
                                                                    <Trash2Icon />
                                                                    Delete Mailbox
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
                            : <Empty className="border border-dashed">
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <InboxIcon />
                                    </EmptyMedia>
                                    <EmptyTitle>{search ? 'No matching mailboxes' : 'No mailboxes yet'}</EmptyTitle>
                                    <EmptyDescription>{search ? 'No mailbox matches your search.' : 'Create a mailbox for each address you want, such as you@ or support@.'}</EmptyDescription>
                                </EmptyHeader>
                                {
                                    search
                                        ? null
                                        : <EmptyContent>
                                            <Button onClick={() => setCreating(true)}>
                                                <PlusIcon data-icon="inline-start" />
                                                Create Mailbox
                                            </Button>
                                        </EmptyContent>
                                }
                            </Empty>
                }
            </CardContent>
            <CreateMailboxDialog zones={zoneList} open={creating} onOpenChange={setCreating} />
            <EditMailboxDialog mailbox={editing} zones={zoneList} onOpenChange={(open) => !open && setEditing(null)} />
            <MailboxForwardingDialog mailbox={forwarding} onOpenChange={(open) => !open && setForwarding(null)} />
            <FiltersDialog mailbox={filtering} onOpenChange={(open) => !open && setFiltering(null)} />
            <MailboxSMTPAccessDialog mailbox={smtpAccess} onOpenChange={(open) => !open && setSMTPAccess(null)} />
        </Card>
    );
}