'use client';

import { AtSignIcon, EllipsisIcon, PencilIcon, PlusIcon, Trash2Icon, TriangleAlertIcon } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import SearchInput from '@/components/SearchInput';
import TableContainer from '@/components/TableContainer';
import CreateAliasDialog from '@/components/domain/aliases/CreateAliasDialog';
import EditAliasDialog from '@/components/domain/aliases/EditAliasDialog';
import { Button } from '@/components/shadcn/button';
import { Card, CardContent } from '@/components/shadcn/card';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useConfirm from '@/hooks/useConfirm';
import useDomain from '@/hooks/useDomain';
import requestAPI from '@/util/requestAPI';
import { useQuery, useQueryClient } from '@tanstack/react-query';

// shownDestinations is how many of an alias's destinations the list shows before summing up the rest
const shownDestinations = 3;

// AliasDestinations lists where an alias sends its email on to, or warns that it has nowhere left to send it
function AliasDestinations({ destinations }) {
    if (destinations.length < 1) {
        return (
            <div className="flex items-center gap-1.5 text-sm text-warning">
                <TriangleAlertIcon className="size-3.5 shrink-0" />
                Nowhere, so its email is rejected
            </div>
        );
    }

    return (
        <div className="flex flex-col gap-0.5 text-sm">
            {destinations.slice(0, shownDestinations).map((destination) => <span key={destination}>{destination}</span>)}
            {
                destinations.length > shownDestinations
                    ? <span className="text-xs text-muted-foreground">and {(destinations.length - shownDestinations).toLocaleString()} more</span>
                    : null
            }
        </div>
    );
}

export default function AliasesList() {
    const { id } = useDomain();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [search, setSearch] = useState('');
    const [creating, setCreating] = useState(false);
    const [editing, setEditing] = useState(null);
    const aliases = useQuery({ queryKey: ['domains', id, 'aliases'], throwOnError: true });

    const remove = async (alias) => {
        const confirmed = await confirm({
            title: `Delete ${alias.address}?`,
            description: 'Email to this address bounces from now on.',
            confirmLabel: 'Delete Alias',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/aliases/${alias.id}`, { method: 'DELETE' });
            await queryClient.invalidateQueries({ queryKey: ['domains'] });

            toast.success(`${alias.address} was deleted`);
        } catch (error) {
            toast.error(error.message);
        }
    };

    const filtered = (aliases.data ?? []).filter((alias) => [alias.address, ...alias.destinations].join(' ').includes(search.trim().toLowerCase()));

    return (
        <Card>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                    <SearchInput value={search} onChange={setSearch} placeholder="Search aliases" />
                    <Button className="w-full md:w-auto" onClick={() => setCreating(true)}>
                        <PlusIcon data-icon="inline-start" />
                        Create Alias
                    </Button>
                </div>
                {
                    !aliases.data
                        ? <Skeleton className="h-40" />
                        : filtered.length > 0
                            ? <TableContainer>
                                <Table>
                                    <TableHeader className="bg-muted/50">
                                        <TableRow>
                                            <TableHead>Alias</TableHead>
                                            <TableHead>Sends email on to</TableHead>
                                            <TableHead className="w-12" />
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {
                                            filtered.map((alias) => (
                                                <TableRow key={alias.id}>
                                                    <TableCell className="align-top font-medium">{alias.address}</TableCell>
                                                    <TableCell>
                                                        <AliasDestinations destinations={alias.destinations} />
                                                    </TableCell>
                                                    <TableCell className="align-top">
                                                        <DropdownMenu>
                                                            <DropdownMenuTrigger asChild>
                                                                <Button variant="ghost" size="icon-sm" aria-label={`Actions for ${alias.address}`}>
                                                                    <EllipsisIcon />
                                                                </Button>
                                                            </DropdownMenuTrigger>
                                                            <DropdownMenuContent align="end" className="w-auto">
                                                                <DropdownMenuItem onClick={() => setEditing(alias)}>
                                                                    <PencilIcon />
                                                                    Edit Alias
                                                                </DropdownMenuItem>
                                                                <DropdownMenuSeparator />
                                                                <DropdownMenuItem variant="destructive" onClick={() => remove(alias)}>
                                                                    <Trash2Icon />
                                                                    Delete Alias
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
                                        <AtSignIcon />
                                    </EmptyMedia>
                                    <EmptyTitle>{search ? 'No matching aliases' : 'No aliases yet'}</EmptyTitle>
                                    <EmptyDescription>
                                        {search ? 'No alias matches your search.' : 'Create an alias for each extra address, such as sales@ or info@, and choose the mailboxes or addresses elsewhere its email goes to.'}
                                    </EmptyDescription>
                                </EmptyHeader>
                                {
                                    search
                                        ? null
                                        : <EmptyContent>
                                            <Button onClick={() => setCreating(true)}>
                                                <PlusIcon data-icon="inline-start" />
                                                Create Alias
                                            </Button>
                                        </EmptyContent>
                                }
                            </Empty>
                }
            </CardContent>
            <CreateAliasDialog open={creating} onOpenChange={setCreating} />
            <EditAliasDialog alias={editing} onOpenChange={(open) => !open && setEditing(null)} />
        </Card>
    );
}