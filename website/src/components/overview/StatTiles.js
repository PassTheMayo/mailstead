import { GlobeIcon, HardDriveIcon, InboxIcon, SendIcon } from 'lucide-react';
import StatTile from '@/components/StatTile';
import formatBytes from '@/util/formatBytes';

export default function StatTiles({ counts }) {
    return (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <StatTile
                label="Domains"
                value={counts.domains.toLocaleString()}
                detail={counts.domains === counts.verified_domains ? 'All set up' : `${counts.domains - counts.verified_domains} still being set up`}
                icon={GlobeIcon}
                href="/domains"
            />
            <StatTile label="Mailboxes" value={counts.mailboxes.toLocaleString()} detail="Across all domains" icon={InboxIcon} href="/domains" />
            <StatTile
                label="Outgoing queue"
                value={counts.queued.toLocaleString()}
                detail={counts.failed > 0 ? `${counts.failed} failed in the last week` : 'Nothing failed this week'}
                icon={SendIcon}
                href="/queue"
            />
            <StatTile label="Storage" value={formatBytes(counts.storage ?? 0)} detail="Email kept in mailboxes" icon={HardDriveIcon} href="/domains" />
        </div>
    );
}