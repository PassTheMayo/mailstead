import { cn } from 'cn';
import { PaperclipIcon, StarIcon } from 'lucide-react';
import displayName from '@/util/displayName';
import formatMessageDate from '@/util/formatMessageDate';

export default function MessageListItem({ message, active, showRecipients, onClick }) {
    const unread = !message.flags.includes('\\Seen');
    const flagged = message.flags.includes('\\Flagged');
    const person = showRecipients
        ? `To: ${message.to.map(displayName).join(', ') || 'no recipients'}`
        : displayName(message.from);

    return (
        <button
            type="button"
            onClick={onClick}
            className={cn(
                'relative flex w-full flex-col gap-0.5 border-b px-4 py-3 text-left transition-colors',
                active ? 'bg-primary/8' : 'hover:bg-muted/60'
            )}
        >
            {unread ? <span className="absolute top-4.5 left-1.5 size-1.5 rounded-full bg-primary" aria-label="Unread" /> : null}
            <div className="flex items-center gap-2">
                <span className={cn('min-w-0 flex-1 truncate text-sm', unread ? 'font-semibold' : 'text-foreground/85')}>{person}</span>
                <span className={cn('shrink-0 text-xs', unread ? 'font-medium text-foreground' : 'text-muted-foreground')}>{formatMessageDate(message.received_at)}</span>
            </div>
            <div className="flex items-center gap-2">
                <span className={cn('min-w-0 flex-1 truncate text-sm', unread ? 'font-medium' : 'text-foreground/85')}>{message.subject || '(no subject)'}</span>
                {message.has_attachments ? <PaperclipIcon className="size-3.5 shrink-0 text-muted-foreground" aria-label="Has attachments" /> : null}
                {flagged ? <StarIcon className="size-3.5 shrink-0 fill-warning text-warning" aria-label="Starred" /> : null}
            </div>
            <div className="truncate text-xs text-muted-foreground">{message.preview || 'No text'}</div>
        </button>
    );
}