'use client';

import { EllipsisIcon, PencilIcon, PlusIcon, Trash2Icon, UsersIcon } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import IconCard from '@/components/IconCard';
import TableContainer from '@/components/TableContainer';
import Timestamp from '@/components/Timestamp';
import AddAdministratorDialog from '@/components/settings/administrators/AddAdministratorDialog';
import EditAdministratorDialog from '@/components/settings/administrators/EditAdministratorDialog';
import { Button } from '@/components/shadcn/button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useConfirm from '@/hooks/useConfirm';
import useSession from '@/hooks/useSession';
import requestAPI from '@/util/requestAPI';
import userName from '@/util/userName';
import { useQuery, useQueryClient } from '@tanstack/react-query';

export default function AdministratorsCard() {
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const session = useSession();
    const [adding, setAdding] = useState(false);
    const [editing, setEditing] = useState(null);
    const users = useQuery({ queryKey: ['users'], throwOnError: true });

    const remove = async (user) => {
        const confirmed = await confirm({
            title: `Remove ${userName(user)}?`,
            description: 'They are signed out and can no longer sign in.',
            confirmLabel: 'Remove',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/users/${user.id}`, { method: 'DELETE' });
            await queryClient.invalidateQueries({ queryKey: ['users'] });
        } catch (error) {
            toast.error(error.message);
        }
    };

    return (
        <IconCard
            title="Administrators"
            description="People who can sign in to this dashboard"
            icon={UsersIcon}
            actions={
                <Button variant="outline" size="sm" onClick={() => setAdding(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Add Administrator
                </Button>
            }
        >
            {
                users.data
                    ? <TableContainer>
                        <Table>
                            <TableHeader className="bg-muted/50">
                                <TableRow>
                                    <TableHead>Name</TableHead>
                                    <TableHead>Last sign-in</TableHead>
                                    <TableHead className="w-12" />
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {
                                    users.data.map((user) => (
                                        <TableRow key={user.id}>
                                            <TableCell>
                                                <div className="font-medium">
                                                    {userName(user)}
                                                    {user.id === session.data?.user?.id ? <span className="ml-2 text-xs font-normal text-muted-foreground">(you)</span> : null}
                                                </div>
                                                <div className="text-xs text-muted-foreground">{user.username}</div>
                                            </TableCell>
                                            <TableCell className="text-muted-foreground">
                                                <Timestamp date={user.last_login_at} />
                                            </TableCell>
                                            <TableCell>
                                                <DropdownMenu>
                                                    <DropdownMenuTrigger asChild>
                                                        <Button variant="ghost" size="icon-sm" aria-label={`Actions for ${userName(user)}`}>
                                                            <EllipsisIcon />
                                                        </Button>
                                                    </DropdownMenuTrigger>
                                                    <DropdownMenuContent align="end" className="w-auto">
                                                        <DropdownMenuItem onClick={() => setEditing(user)}>
                                                            <PencilIcon />
                                                            Edit Name
                                                        </DropdownMenuItem>
                                                        {
                                                            user.id !== session.data?.user?.id
                                                                ? <>
                                                                    <DropdownMenuSeparator />
                                                                    <DropdownMenuItem variant="destructive" onClick={() => remove(user)}>
                                                                        <Trash2Icon />
                                                                        Remove Administrator
                                                                    </DropdownMenuItem>
                                                                </>
                                                                : null
                                                        }
                                                    </DropdownMenuContent>
                                                </DropdownMenu>
                                            </TableCell>
                                        </TableRow>
                                    ))
                                }
                            </TableBody>
                        </Table>
                    </TableContainer>
                    : <Skeleton className="h-24" />
            }
            <AddAdministratorDialog open={adding} onOpenChange={setAdding} />
            <EditAdministratorDialog user={editing} onOpenChange={(open) => !open && setEditing(null)} />
        </IconCard>
    );
}