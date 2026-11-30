import { cn } from 'cn';
import { MailboxIcon } from 'lucide-react';

export default function Logo({ className = '', showName = true, version = null }) {
    return (
        <div className={cn('flex items-center gap-2.5', className)}>
            <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground shadow-sm">
                <MailboxIcon className="size-4.5" />
            </div>
            {
                showName
                    ? <span className="flex flex-col">
                        <span className={cn('text-base font-semibold tracking-tight', version ? 'leading-tight' : null)}>Mailstead</span>
                        {version ? <span className="text-xs leading-tight text-muted-foreground">{version}</span> : null}
                    </span>
                    : null
            }
        </div>
    );
}