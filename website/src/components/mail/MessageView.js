'use client';

import { format } from 'date-fns';
import { ArchiveIcon, ArrowLeftIcon, DownloadIcon, EllipsisVerticalIcon, FolderInputIcon, ForwardIcon, MailIcon, MailOpenIcon, OctagonAlertIcon, PaperclipIcon, ReplyAllIcon, ReplyIcon, StarIcon, Trash2Icon } from 'lucide-react';
import { useEffect } from 'react';
import { toast } from 'sonner';
import ErrorCard from '@/components/ErrorCard';
import UserAvatar from '@/components/layout/UserAvatar';
import AuthResults from '@/components/mail/AuthResults';
import MessageBody from '@/components/mail/MessageBody';
import folderMeta from '@/components/mail/folderMeta';
import { Button } from '@/components/shadcn/button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/shadcn/dropdown-menu';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/shadcn/tooltip';
import useMailParams from '@/hooks/useMailParams';
import displayName from '@/util/displayName';
import formatAddress from '@/util/formatAddress';
import formatBytes from '@/util/formatBytes';
import requestAPI from '@/util/requestAPI';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

function ToolbarButton({ label, icon: Icon, onClick, disabled = false }) {
    return (
        <Tooltip>
            <TooltipTrigger asChild>
                <Button variant="ghost" size="icon" onClick={onClick} disabled={disabled} aria-label={label}>
                    <Icon />
                </Button>
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    );
}

export default function MessageView({ folders, onCompose }) {
    const queryClient = useQueryClient();
    const { mailboxID, messageID, navigate } = useMailParams();

    const query = useQuery({
        queryKey: ['mail', mailboxID, 'messages', messageID],
        enabled: Boolean(messageID),
        throwOnError: false
    });

    const message = query.data?.message;

    const refresh = () => Promise.all([
        queryClient.invalidateQueries({ queryKey: ['mail', mailboxID] }),
        queryClient.invalidateQueries({ queryKey: ['mail', 'mailboxes'] })
    ]);

    const update = useMutation({
        mutationFn: (changes) => requestAPI(`/api/mail/${mailboxID}/messages/update`, { method: 'POST', body: { ids: [messageID], ...changes } }),
        onSuccess: refresh,
        onError: (error) => toast.error(error.message)
    });

    const remove = useMutation({
        mutationFn: () => requestAPI(`/api/mail/${mailboxID}/messages/delete`, { method: 'POST', body: { ids: [messageID] } }),
        onSuccess: () => {
            navigate({ message: null }, { replace: true });
            refresh();
        },
        onError: (error) => toast.error(error.message)
    });

    // Opening an unread email marks it read
    useEffect(() => {
        if (message && !message.flags.includes('\\Seen')) update.mutate({ seen: true });
    }, [message?.id]);

    if (!messageID) {
        return (
            <Empty className="h-full">
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <MailIcon />
                    </EmptyMedia>
                    <EmptyTitle>No email selected</EmptyTitle>
                    <EmptyDescription>Choose an email from the list to read it.</EmptyDescription>
                </EmptyHeader>
            </Empty>
        );
    }

    if (query.error) return <div className="p-6"><ErrorCard error={query.error} description="This email could not be opened." /></div>;

    if (!query.data) {
        return (
            <div className="flex flex-col gap-4 p-6">
                <Skeleton className="h-8 w-2/3" />
                <Skeleton className="h-12 w-1/2" />
                <Skeleton className="h-64" />
            </div>
        );
    }

    const folder = folders?.find((item) => item.id === message.folder_id);
    const special = (use) => folders?.find((item) => item.special_use === use);
    const archive = special('\\Archive');
    const junk = special('\\Junk');
    const flagged = message.flags.includes('\\Flagged');
    const moveTo = (target) => update.mutate({ folder_id: target.id }, { onSuccess: () => navigate({ message: null }, { replace: true }) });

    return (
        <div className="flex h-full min-h-0 flex-col">
            <div className="flex items-center gap-1 border-b px-2 py-2 md:px-4">
                <Button variant="ghost" size="icon" className="lg:hidden" onClick={() => navigate({ message: null })} aria-label="Back to the list">
                    <ArrowLeftIcon />
                </Button>
                <ToolbarButton label="Reply" icon={ReplyIcon} onClick={() => onCompose({ mode: 'reply', message: query.data })} />
                <ToolbarButton label="Reply all" icon={ReplyAllIcon} onClick={() => onCompose({ mode: 'replyAll', message: query.data })} />
                <ToolbarButton label="Forward" icon={ForwardIcon} onClick={() => onCompose({ mode: 'forward', message: query.data })} />
                <div className="mx-1 h-5 w-px bg-border" />
                {archive && folder?.id !== archive.id ? <ToolbarButton label="Archive" icon={ArchiveIcon} onClick={() => moveTo(archive)} /> : null}
                <ToolbarButton label={folder?.special_use === '\\Trash' ? 'Delete forever' : 'Delete'} icon={Trash2Icon} onClick={() => remove.mutate()} disabled={remove.isPending} />
                <ToolbarButton label={flagged ? 'Remove star' : 'Star'} icon={StarIcon} onClick={() => update.mutate({ flagged: !flagged })} />
                <div className="ml-auto" />
                <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon" aria-label="More actions">
                            <EllipsisVerticalIcon />
                        </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="w-auto min-w-52 max-w-(--radix-dropdown-menu-content-available-width)">
                        <DropdownMenuItem onClick={() => update.mutate({ seen: false }, { onSuccess: () => navigate({ message: null }, { replace: true }) })}>
                            <MailOpenIcon />
                            Mark as unread
                        </DropdownMenuItem>
                        {
                            junk && folder?.id !== junk.id
                                ? <DropdownMenuItem onClick={() => moveTo(junk)}>
                                    <OctagonAlertIcon />
                                    Move to Junk
                                </DropdownMenuItem>
                                : null
                        }
                        <DropdownMenuItem asChild>
                            <a href={`/api/mail/${mailboxID}/messages/${messageID}/raw`} download>
                                <DownloadIcon />
                                Download original
                            </a>
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuLabel className="flex items-center gap-2">
                            <FolderInputIcon className="size-4" />
                            Move to
                        </DropdownMenuLabel>
                        {
                            folders?.filter((item) => item.id !== message.folder_id).map((item) => {
                                const meta = folderMeta(item);

                                return (
                                    <DropdownMenuItem key={item.id} onClick={() => moveTo(item)}>
                                        <meta.icon />
                                        {item.name === 'INBOX' || item.special_use ? meta.label : item.name}
                                    </DropdownMenuItem>
                                );
                            })
                        }
                    </DropdownMenuContent>
                </DropdownMenu>
            </div>
            <div className="min-h-0 flex-1 overflow-y-auto">
                <article className="mx-auto flex max-w-4xl flex-col gap-5 p-4 md:p-6">
                    <h1 className="text-xl font-bold tracking-tight break-words">{message.subject || '(no subject)'}</h1>
                    <div className="flex items-start gap-3">
                        <UserAvatar name={displayName(message.from)} className="size-10" />
                        <div className="min-w-0 flex-1">
                            <div className="flex flex-wrap items-baseline justify-between gap-x-3">
                                <div className="min-w-0 truncate text-sm">
                                    <span className="font-semibold">{displayName(message.from)}</span>
                                    {message.from?.name ? <span className="text-muted-foreground"> &lt;{message.from.address}&gt;</span> : null}
                                </div>
                                <time className="shrink-0 text-xs text-muted-foreground">{format(message.date ?? message.received_at, 'PPp')}</time>
                            </div>
                            <div className="mt-0.5 text-xs break-words text-muted-foreground">
                                To {message.to.map(formatAddress).join(', ') || 'undisclosed recipients'}
                                {message.cc.length > 0 ? <> · Cc {message.cc.map(formatAddress).join(', ')}</> : null}
                            </div>
                            <AuthResults auth={message.auth} className="mt-2" />
                        </div>
                    </div>
                    {
                        folder?.special_use === '\\Junk'
                            ? <div className="flex items-start gap-2 rounded-lg border border-warning/40 bg-warning/10 px-3 py-2 text-sm">
                                <OctagonAlertIcon className="mt-0.5 size-4 shrink-0 text-warning" />
                                <span>This email was put in Junk because it failed the sender&apos;s authentication checks. Be careful with its links and attachments.</span>
                            </div>
                            : null
                    }
                    <MessageBody html={query.data.html} text={query.data.text} />
                    {
                        query.data.attachments.length > 0
                            ? <div className="flex flex-col gap-2">
                                <div className="flex items-center gap-2 text-sm font-medium">
                                    <PaperclipIcon className="size-4" />
                                    {query.data.attachments.length === 1 ? '1 attachment' : `${query.data.attachments.length} attachments`}
                                </div>
                                <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
                                    {
                                        query.data.attachments.map((attachment) => (
                                            <a
                                                key={attachment.index}
                                                href={`/api/mail/${mailboxID}/messages/${messageID}/attachments/${attachment.index}`}
                                                download={attachment.filename}
                                                className="flex items-center gap-3 rounded-lg border px-3 py-2 transition-colors hover:bg-muted"
                                            >
                                                <div className="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted">
                                                    <DownloadIcon className="size-4 text-muted-foreground" />
                                                </div>
                                                <div className="min-w-0">
                                                    <div className="truncate text-sm font-medium">{attachment.filename}</div>
                                                    <div className="text-xs text-muted-foreground">{formatBytes(attachment.size)}</div>
                                                </div>
                                            </a>
                                        ))
                                    }
                                </div>
                            </div>
                            : null
                    }
                </article>
            </div>
        </div>
    );
}