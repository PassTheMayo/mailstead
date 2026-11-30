import { ArrowDownLeftIcon, ArrowUpRightIcon } from 'lucide-react';
import StatusBadge from '@/components/StatusBadge';

const statuses = {
    delivered: { label: 'Delivered', tone: 'success' },
    sent: { label: 'Sent', tone: 'success' },
    junk: { label: 'Junk', tone: 'warning' },
    deferred: { label: 'Deferred', tone: 'warning' },
    rejected: { label: 'Rejected', tone: 'danger' },
    bounced: { label: 'Bounced', tone: 'danger' }
};

export function EventStatusBadge({ status }) {
    const { label, tone } = statuses[status] ?? { label: status, tone: 'neutral' };

    return <StatusBadge tone={tone}>{label}</StatusBadge>;
}

export function DirectionIcon({ direction }) {
    return direction === 'inbound'
        ? <ArrowDownLeftIcon className="size-4 text-chart-1" aria-label="Incoming" />
        : <ArrowUpRightIcon className="size-4 text-chart-2" aria-label="Outgoing" />;
}