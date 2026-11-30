import { ArrowDownLeftIcon, ArrowUpRightIcon, HardDriveIcon, InboxIcon } from 'lucide-react';
import StatTile from '@/components/StatTile';
import formatBytes from '@/util/formatBytes';

// DomainStatTiles are a domain's numbers at a glance: its email over the last two weeks, its mailboxes and the storage
// they use
export default function DomainStatTiles({ domain, overview }) {
    const totals = overview.stats.reduce((sum, day) => ({
        received: sum.received + day.received,
        sent: sum.sent + day.sent,
        rejected: sum.rejected + day.rejected,
        bounced: sum.bounced + day.bounced
    }), { received: 0, sent: 0, rejected: 0, bounced: 0 });

    return (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <StatTile
                label="Received"
                value={totals.received.toLocaleString()}
                detail={totals.rejected > 0 ? `Last two weeks · ${totals.rejected.toLocaleString()} rejected` : 'Last two weeks'}
                icon={ArrowDownLeftIcon}
            />
            <StatTile
                label="Sent"
                value={totals.sent.toLocaleString()}
                detail={totals.bounced > 0 ? `Last two weeks · ${totals.bounced.toLocaleString()} bounced` : 'Last two weeks'}
                icon={ArrowUpRightIcon}
            />
            <StatTile
                label="Mailboxes"
                value={domain.mailbox_count.toLocaleString()}
                detail={domain.catch_all_mailbox_id ? 'Catch-all turned on' : 'No catch-all'}
                icon={InboxIcon}
                href={`/domain/mailboxes?id=${domain.id}`}
            />
            <StatTile
                label="Storage"
                value={formatBytes(overview.storage)}
                detail="Email kept in its mailboxes"
                icon={HardDriveIcon}
                href={`/domain/mailboxes?id=${domain.id}`}
            />
        </div>
    );
}