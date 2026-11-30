import { cn } from 'cn';
import { Avatar, AvatarFallback } from '@/components/shadcn/avatar';
import initials from '@/util/initials';

export default function UserAvatar({ name, className = '' }) {
    return (
        <Avatar className={cn('size-8', className)}>
            <AvatarFallback className="bg-foreground/8 text-xs font-semibold text-foreground">{initials(name)}</AvatarFallback>
        </Avatar>
    );
}