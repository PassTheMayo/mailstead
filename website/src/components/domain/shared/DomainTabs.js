'use client';

import NavigationTabs from '@/components/NavigationTabs';
import useDomain from '@/hooks/useDomain';

const tabs = [
    { text: 'Overview', path: '/domain' },
    { text: 'Mailboxes', path: '/domain/mailboxes' },
    { text: 'Aliases', path: '/domain/aliases' },
    { text: 'Zones', path: '/domain/zones' },
    { text: 'API keys', path: '/domain/api-keys' },
    { text: 'Setup', path: '/domain/setup' },
    { text: 'Settings', path: '/domain/settings' }
];

// DomainTabs are the tabs between a domain's pages, with its mailbox count on the Mailboxes tab
export default function DomainTabs() {
    const { id, data } = useDomain();

    return (
        <NavigationTabs
            label="Domain"
            items={
                tabs.map((tab) => ({
                    ...tab,
                    link: `${tab.path}?id=${id}`,
                    count: tab.path === '/domain/mailboxes' ? data.mailbox_count : undefined
                }))
            }
        />
    );
}