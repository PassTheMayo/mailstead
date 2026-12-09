'use client';

import { FolderInputIcon, Trash2Icon } from 'lucide-react';
import { toast } from 'sonner';
import folderMeta from '@/components/mail/folderMeta';
import { Button } from '@/components/shadcn/button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import useConfirm from '@/hooks/useConfirm';
import useMailParams from '@/hooks/useMailParams';
import pluralize from '@/util/pluralize';
import requestAPI from '@/util/requestAPI';
import { useMutation, useQueryClient } from '@tanstack/react-query';

// MessageSelectionActions moves the emails checked in the list to another folder, or deletes them: to Trash, or for
// good when they already are in Trash
export default function MessageSelectionActions({ folders, selected, onDone }) {
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const { mailboxID, folderID, messageID, navigate } = useMailParams();
    const inTrash = folders?.find((folder) => folder.id === folderID)?.special_use === '\\Trash';

    // An action that fails part way has still changed some emails, so the list and counts are fetched again either way
    const refresh = () => Promise.all([
        queryClient.invalidateQueries({ queryKey: ['mail', mailboxID] }),
        queryClient.invalidateQueries({ queryKey: ['mail', 'mailboxes'] })
    ]);

    const finish = (ids, summary) => {
        if (ids.includes(messageID)) navigate({ message: null }, { replace: true });

        onDone();
        toast.success(summary);
    };

    const move = useMutation({
        mutationFn: ({ ids, folder }) => requestAPI(`/api/mail/${mailboxID}/messages/update`, { method: 'POST', body: { ids, folder_id: folder.id } }),
        onSuccess: (data, { ids, folder }) => finish(ids, `${pluralize(ids.length, 'email')} moved to ${folderMeta(folder).path}`),
        onError: (error) => toast.error(error.message),
        onSettled: refresh
    });

    const remove = useMutation({
        mutationFn: (ids) => requestAPI(`/api/mail/${mailboxID}/messages/delete`, { method: 'POST', body: { ids } }),
        onSuccess: (data, ids) => finish(ids, `${pluralize(ids.length, 'email')} ${inTrash ? 'deleted forever' : 'moved to Trash'}`),
        onError: (error) => toast.error(error.message),
        onSettled: refresh
    });

    const deleteSelected = async () => {
        if (inTrash) {
            const confirmed = await confirm({
                title: `Delete ${pluralize(selected.length, 'email')} forever?`,
                description: 'They are deleted for good and cannot be brought back.',
                confirmLabel: 'Delete Forever',
                destructive: true
            });

            if (!confirmed) return;
        }

        remove.mutate(selected);
    };

    const pending = move.isPending || remove.isPending;

    return (
        <>
            <DropdownMenu>
                <DropdownMenuTrigger asChild>
                    <Button variant="outline" disabled={pending}>
                        <FolderInputIcon data-icon="inline-start" />
                        Move to
                    </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="start" className="w-auto">
                    {
                        folders?.filter((folder) => folder.id !== folderID).map((folder) => {
                            const meta = folderMeta(folder);

                            return (
                                <DropdownMenuItem key={folder.id} onClick={() => move.mutate({ ids: selected, folder })}>
                                    <meta.icon />
                                    {meta.path}
                                </DropdownMenuItem>
                            );
                        })
                    }
                </DropdownMenuContent>
            </DropdownMenu>
            <Button variant="outline" onClick={deleteSelected} disabled={pending}>
                <Trash2Icon data-icon="inline-start" />
                {inTrash ? 'Delete forever' : 'Delete'}
            </Button>
        </>
    );
}