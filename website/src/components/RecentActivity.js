import { ActivityIcon } from 'lucide-react';
import Link from 'next/link';
import IconCard from '@/components/IconCard';
import Timestamp from '@/components/Timestamp';
import { DirectionIcon, EventStatusBadge } from '@/components/logs/EventStatusBadge';
import { Button } from '@/components/shadcn/button';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/shadcn/empty';

export default function RecentActivity({ events }) {
    return (
        <IconCard
            title="Recent activity"
            description="The latest emails in and out"
            icon={ActivityIcon}
            actions={
                <Button variant="outline" size="sm" asChild>
                    <Link href="/logs">View mail log</Link>
                </Button>
            }
        >
            {
                events.length > 0
                    ? <ul className="-my-2 divide-y">
                        {
                            events.map((event) => (
                                <li key={event.id} className="flex items-center gap-3 py-2.5">
                                    <DirectionIcon direction={event.direction} />
                                    <div className="min-w-0 flex-1">
                                        <div className="truncate text-sm font-medium">{event.subject || '(no subject)'}</div>
                                        <div className="truncate text-xs text-muted-foreground">{event.from || 'Unknown sender'} → {event.to.join(', ')}</div>
                                    </div>
                                    <div className="flex shrink-0 flex-col items-end gap-1 text-xs text-muted-foreground">
                                        <EventStatusBadge status={event.status} />
                                        <Timestamp date={event.timestamp} />
                                    </div>
                                </li>
                            ))
                        }
                    </ul>
                    : <Empty className="border border-dashed">
                        <EmptyHeader>
                            <EmptyTitle>No email yet</EmptyTitle>
                            <EmptyDescription>Emails this server receives and sends show up here.</EmptyDescription>
                        </EmptyHeader>
                    </Empty>
            }
        </IconCard>
    );
}