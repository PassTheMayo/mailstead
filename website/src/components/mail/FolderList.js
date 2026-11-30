'use client';

import { cn } from 'cn';
import { EllipsisIcon, PencilIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import FolderDialog from '@/components/mail/FolderDialog';
import folderMeta from '@/components/mail/folderMeta';
import { Button } from '@/components/shadcn/button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Skeleton } from '@/components/shadcn/skeleton';
import useConfirm from '@/hooks/useConfirm';
import useMailParams from '@/hooks/useMailParams';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

export default function FolderList({ folders, onSelect = null }) {
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const { mailboxID, folderID, navigate } = useMailParams();
    const [creating, setCreating] = useState(false);
    const [renaming, setRenaming] = useState(null);

    const remove = async (folder) => {
        const confirmed = await confirm({
            title: `Delete the ${folder.name} folder?`,
            description: `Its ${folder.total.toLocaleString()} emails are deleted for good.`,
            confirmLabel: 'Delete Folder',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/mail/${mailboxID}/folders/${folder.id}`, { method: 'DELETE' });
            await queryClient.invalidateQueries({ queryKey: ['mail', mailboxID, 'folders'] });

            if (folder.id === folderID) navigate({ folder: null, message: null }, { replace: true });
        } catch (error) {
            toast.error(error.message);
        }
    };

    if (!folders) {
        return (
            <div className="flex flex-col gap-1.5 px-2">
                {[0, 1, 2, 3, 4, 5].map((index) => <Skeleton key={index} className="h-8" />)}
            </div>
        );
    }

    return (
        <nav className="flex flex-col gap-0.5 px-2">
            {
                folders.map((folder) => {
                    const meta = folderMeta(folder);
                    const active = folder.id === folderID;

                    return (
                        <div key={folder.id} className="group/folder relative">
                            <button
                                type="button"
                                onClick={() => {
                                    navigate({ folder: folder.id, message: null });
                                    onSelect?.();
                                }}
                                className={cn(
                                    'flex h-8 w-full items-center gap-2.5 rounded-lg pr-2 text-left text-sm transition-colors',
                                    active ? 'bg-sidebar-accent font-medium text-sidebar-accent-foreground' : 'text-foreground/80 hover:bg-sidebar-accent hover:text-foreground'
                                )}
                                style={{ paddingLeft: `${0.625 + meta.depth * 0.875}rem` }}
                            >
                                <meta.icon className={cn('size-4 shrink-0', active ? 'text-primary' : '')} />
                                <span className="min-w-0 flex-1 truncate">{meta.label}</span>
                                {
                                    folder.unread > 0
                                        ? <span className={cn('text-xs font-semibold text-foreground tabular-nums', folder.special_use ? '' : 'group-hover/folder:hidden')}>{folder.unread}</span>
                                        : null
                                }
                            </button>
                            {
                                !folder.special_use && folder.name !== 'INBOX'
                                    ? <DropdownMenu>
                                        <DropdownMenuTrigger asChild>
                                            <Button variant="ghost" size="icon-xs" className="absolute top-1 right-1 hidden group-hover/folder:inline-flex data-[state=open]:inline-flex" aria-label={`Actions for ${meta.label}`}>
                                                <EllipsisIcon />
                                            </Button>
                                        </DropdownMenuTrigger>
                                        <DropdownMenuContent align="start" className="w-auto">
                                            <DropdownMenuItem onClick={() => setRenaming(folder)}>
                                                <PencilIcon />
                                                Rename
                                            </DropdownMenuItem>
                                            <DropdownMenuItem variant="destructive" onClick={() => remove(folder)}>
                                                <Trash2Icon />
                                                Delete
                                            </DropdownMenuItem>
                                        </DropdownMenuContent>
                                    </DropdownMenu>
                                    : null
                            }
                        </div>
                    );
                })
            }
            <button type="button" onClick={() => setCreating(true)} className="mt-1 flex h-8 items-center gap-2.5 rounded-lg px-2.5 text-sm text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-foreground">
                <PlusIcon className="size-4" />
                New folder
            </button>
            <FolderDialog mailboxID={mailboxID} open={creating} onOpenChange={setCreating} />
            <FolderDialog mailboxID={mailboxID} folder={renaming} open={renaming !== null} onOpenChange={(open) => !open && setRenaming(null)} />
        </nav>
    );
}