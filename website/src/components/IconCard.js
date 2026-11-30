import { cn } from 'cn';
import { CircleHelpIcon } from 'lucide-react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/shadcn/card';

// IconCard is a card with a header (icon, title, description and actions) set off from its content by a divider
export default function IconCard({
    title = 'No title',
    description = null,
    icon: Icon = CircleHelpIcon,
    iconClassName = '',
    actions = null,
    className = '',
    children
}) {
    return (
        <Card className={className}>
            <CardHeader className={cn('flex flex-col gap-3 md:flex-row md:items-center md:justify-between', children ? 'border-b' : '')}>
                <div className="flex min-w-0 items-center gap-3">
                    <div className={cn('flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground', iconClassName)}>
                        <Icon className="size-4.5" />
                    </div>
                    <div className="min-w-0">
                        <CardTitle className="font-bold tracking-tight">{title}</CardTitle>
                        {
                            description
                                ? <CardDescription>{description}</CardDescription>
                                : null
                        }
                    </div>
                </div>
                {
                    actions
                        ? <div className="flex flex-wrap items-center gap-2">{actions}</div>
                        : null
                }
            </CardHeader>
            {
                children
                    ? <CardContent className="flex flex-1 flex-col gap-5">{children}</CardContent>
                    : null
            }
        </Card>
    );
}