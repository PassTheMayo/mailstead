'use client';

import { EllipsisIcon, KeyRoundIcon, NetworkIcon, PencilIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import IconCard from '@/components/IconCard';
import TableContainer from '@/components/TableContainer';
import Timestamp from '@/components/Timestamp';
import CreateAPIKeyDialog from '@/components/domain/api-keys/CreateAPIKeyDialog';
import EditAPIKeyDialog from '@/components/domain/api-keys/EditAPIKeyDialog';
import { Button } from '@/components/shadcn/button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useConfirm from '@/hooks/useConfirm';
import useDomain from '@/hooks/useDomain';
import requestAPI from '@/util/requestAPI';
import { useQuery, useQueryClient } from '@tanstack/react-query';

export default function APIKeysList() {
    const { id } = useDomain();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [creating, setCreating] = useState(false);
    const [editing, setEditing] = useState(null);
    const keys = useQuery({ queryKey: ['domains', id, 'api-keys'], throwOnError: true });

    const remove = async (key) => {
        const confirmed = await confirm({
            title: `Delete the ${key.name} key?`,
            description: 'Apps using it can no longer send email. This cannot be undone.',
            confirmLabel: 'Delete Key',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/api-keys/${key.id}`, { method: 'DELETE' });
            await queryClient.invalidateQueries({ queryKey: ['domains', id, 'api-keys'] });

            toast.success(`The ${key.name} key was deleted`);
        } catch (error) {
            toast.error(error.message);
        }
    };

    return (
        <IconCard
            title="API keys"
            description="Keys apps send email with, through the REST API or SMTP"
            icon={KeyRoundIcon}
            actions={
                <Button className="w-full md:w-auto" onClick={() => setCreating(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Create API Key
                </Button>
            }
        >
            {
                !keys.data
                    ? <Skeleton className="h-24" />
                    : keys.data.length > 0
                        ? <TableContainer>
                            <Table>
                                <TableHeader className="bg-muted/50">
                                    <TableRow>
                                        <TableHead>Name</TableHead>
                                        <TableHead>Key</TableHead>
                                        <TableHead className="hidden md:table-cell">Created</TableHead>
                                        <TableHead>Last used</TableHead>
                                        <TableHead className="w-12" />
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {
                                        keys.data.map((key) => (
                                            <TableRow key={key.id}>
                                                <TableCell>
                                                    <div className="font-medium">{key.name}</div>
                                                    {
                                                        key.allowed_ips?.length > 0
                                                            ? <div className="mt-0.5 flex items-center gap-1 text-xs text-muted-foreground">
                                                                <NetworkIcon className="size-3 shrink-0" />
                                                                <span className="truncate">Only from {key.allowed_ips.join(', ')}</span>
                                                            </div>
                                                            : null
                                                    }
                                                </TableCell>
                                                <TableCell className="font-mono text-xs text-muted-foreground">{key.prefix}…</TableCell>
                                                <TableCell className="hidden text-muted-foreground md:table-cell">
                                                    <Timestamp date={key.created_at} />
                                                </TableCell>
                                                <TableCell className="text-muted-foreground">
                                                    <Timestamp date={key.last_used_at} />
                                                </TableCell>
                                                <TableCell>
                                                    <DropdownMenu>
                                                        <DropdownMenuTrigger asChild>
                                                            <Button variant="ghost" size="icon-sm" aria-label={`Actions for the ${key.name} key`}>
                                                                <EllipsisIcon />
                                                            </Button>
                                                        </DropdownMenuTrigger>
                                                        <DropdownMenuContent align="end" className="w-auto">
                                                            <DropdownMenuItem onClick={() => setEditing(key)}>
                                                                <PencilIcon />
                                                                Edit or Limit Addresses
                                                            </DropdownMenuItem>
                                                            <DropdownMenuSeparator />
                                                            <DropdownMenuItem variant="destructive" onClick={() => remove(key)}>
                                                                <Trash2Icon />
                                                                Delete Key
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
                                <EmptyTitle>No API keys yet</EmptyTitle>
                                <EmptyDescription>Create one for each app that sends email, so you can revoke them one at a time.</EmptyDescription>
                            </EmptyHeader>
                        </Empty>
            }
            <CreateAPIKeyDialog open={creating} onOpenChange={setCreating} />
            <EditAPIKeyDialog apiKey={editing} onOpenChange={(open) => !open && setEditing(null)} />
        </IconCard>
    );
}