import { cn } from 'cn';
import Link from 'next/link';
import { Card, CardContent } from '@/components/shadcn/card';

// StatTile is a number to take in at a glance, linking to more about it when it has an href
export default function StatTile({
    label,
    value,
    detail,
    icon: Icon,
    href = null
}) {
    const tile = (
        <Card className={cn('h-full', href ? 'transition-[translate,box-shadow] hover:-translate-y-px hover:shadow-card-raised' : '')}>
            <CardContent className="flex h-full flex-col gap-1.5">
                <div className="flex items-center justify-between text-sm text-muted-foreground">
                    {label}
                    <Icon className="size-4" />
                </div>
                <div className="text-2xl font-semibold tracking-tight tabular-nums">{value}</div>
                <div className="text-xs text-muted-foreground">{detail}</div>
            </CardContent>
        </Card>
    );

    return href ? <Link href={href}>{tile}</Link> : tile;
}