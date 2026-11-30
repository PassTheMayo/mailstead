import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import PageHeader from '@/components/layout/PageHeader';
import ServicesCard from '@/components/settings/services/ServicesCard';
import SettingsTabs from '@/components/settings/shared/SettingsTabs';

export const metadata = {
    title: 'Services'
};

export default function Page() {
    return (
        <>
            <PageHeader
                breadcrumb={[
                    { text: 'Settings', link: '/settings' },
                    { text: 'Services' }
                ]}
            />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Settings" description="The mail services and the ports they listen on." />
                <SettingsTabs />
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <ServicesCard />
                </ErrorBoundary>
            </div>
        </>
    );
}