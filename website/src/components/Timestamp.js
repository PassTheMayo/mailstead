'use client';

import { format, formatDistanceToNowStrict } from 'date-fns';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/shadcn/tooltip';

// Timestamp shows how long ago (or how far ahead) a date is, with the exact date on hover
export default function Timestamp({ date, fallback = 'Never' }) {
    if (!date) return <span className="text-muted-foreground">{fallback}</span>;

    const value = date instanceof Date ? date : new Date(date);
    const relative = formatDistanceToNowStrict(value, { addSuffix: true });

    return (
        <Tooltip>
            <TooltipTrigger asChild>
                <time dateTime={value.toISOString()} className="whitespace-nowrap">{relative}</time>
            </TooltipTrigger>
            <TooltipContent>{format(value, 'PPpp')}</TooltipContent>
        </Tooltip>
    );
}