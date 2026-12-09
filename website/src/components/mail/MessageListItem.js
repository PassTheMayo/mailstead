import { cn } from 'cn';
import { PaperclipIcon, StarIcon } from 'lucide-react';
import { Checkbox } from '@/components/shadcn/checkbox';
import displayName from '@/util/displayName';
import formatMessageDate from '@/util/formatMessageDate';

// MessageListItem is one email in the list: clicking it opens the email, and its checkbox selects it to move or delete
// with others
export default function MessageListItem({
    message,
    active,
    checked,
    showRecipients,
    onClick,
    onCheck
}) {
    const unread = !message.flags.includes('\\Seen');
    const flagged = message.flags.includes('\\Flagged');
    const person = showRecipients
        ? `To: ${message.to.map(displayName).join(', ') || 'no recipients'}`
        : displayName(message.from);

    return (
        <div className={cn('relative border-b transition-colors select-none', active ? 'bg-primary/8' : 'hover:bg-muted/60')}>
            <button type="button" onClick={onClick} className="flex w-full flex-col gap-0.5 py-3 pr-4 pl-11 text-left">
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
            <Checkbox checked={checked} onClick={onCheck} className="absolute top-3.5 left-4" aria-label={`Select ${message.subject || '(no subject)'}`} />
        </div>
    );
}