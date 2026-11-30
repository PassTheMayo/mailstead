import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import PageHeader from '@/components/layout/PageHeader';
import AdministratorsCard from '@/components/settings/administrators/AdministratorsCard';
import SettingsTabs from '@/components/settings/shared/SettingsTabs';

export const metadata = {
    title: 'Administrators'
};

export default function Page() {
    return (
        <>
            <PageHeader
                breadcrumb={[
                    { text: 'Settings', link: '/settings' },
                    { text: 'Administrators' }
                ]}
            />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Settings" description="The people who can sign in to this dashboard." />
                <SettingsTabs />
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <AdministratorsCard />
                </ErrorBoundary>
            </div>
        </>
    );
}