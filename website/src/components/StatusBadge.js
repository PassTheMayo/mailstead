import { cn } from 'cn';
import { Badge } from '@/components/shadcn/badge';

const tones = {
    success: 'border-success/25 bg-success/10 text-success',
    warning: 'border-warning/30 bg-warning/12 text-[color-mix(in_oklch,var(--warning),black_35%)] dark:text-warning',
    danger: 'border-destructive/25 bg-destructive/10 text-destructive',
    info: 'border-primary/25 bg-primary/10 text-primary',
    neutral: 'border-border bg-muted text-muted-foreground'
};

// StatusBadge is a small colored label for a state, such as Verified or Failed
export default function StatusBadge({
    tone = 'neutral',
    icon: Icon = null,
    className = '',
    children,
    ...props
}) {
    return (
        <Badge className={cn('gap-1', tones[tone], className)} {...props}>
            {Icon ? <Icon data-icon="inline-start" /> : <span className="size-1.5 rounded-full bg-current" />}
            {children}
        </Badge>
    );
}