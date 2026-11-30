import NavigationTabs from '@/components/NavigationTabs';

const tabs = [
    { text: 'General', path: '/settings', link: '/settings' },
    { text: 'Checks', path: '/settings/checks', link: '/settings/checks' },
    { text: 'Services', path: '/settings/services', link: '/settings/services' },
    { text: 'Administrators', path: '/settings/administrators', link: '/settings/administrators' }
];

// SettingsTabs are the tabs between the server settings pages
export default function SettingsTabs() {
    return <NavigationTabs label="Settings" items={tabs} />;
}