import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import PageHeader from '@/components/layout/PageHeader';
import ServerChecksCard from '@/components/settings/checks/ServerChecksCard';
import SettingsTabs from '@/components/settings/shared/SettingsTabs';

export const metadata = {
    title: 'Checks'
};

export default function Page() {
    return (
        <>
            <PageHeader
                breadcrumb={[
                    { text: 'Settings', link: '/settings' },
                    { text: 'Checks' }
                ]}
            />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Settings" description="Whether the server is set up to send email that other providers trust." />
                <SettingsTabs />
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <ServerChecksCard />
                </ErrorBoundary>
            </div>
        </>
    );
}