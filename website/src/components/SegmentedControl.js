'use client';

import { cn } from 'cn';

// SegmentedControl picks one of a few options, such as a list's filter, styled like NavigationTabs
export default function SegmentedControl({
    label,
    value,
    options,
    onChange,
    className = ''
}) {
    return (
        <div
            className={cn('inline-flex h-8 items-center gap-0.5 rounded-full border bg-muted/50 p-0.5', className)}
            role="radiogroup"
            aria-label={label}
        >
            {
                options.map((option) => (
                    <button
                        type="button"
                        role="radio"
                        aria-checked={option.value === value}
                        className={cn(
                            'h-full flex-1 rounded-full px-3 text-sm font-medium whitespace-nowrap transition-colors',
                            option.value === value ? 'bg-background text-foreground shadow-sm dark:bg-secondary' : 'text-muted-foreground hover:text-foreground'
                        )}
                        onClick={() => onChange(option.value)}
                        key={option.value}
                    >
                        {option.text}
                    </button>
                ))
            }
        </div>
    );
}