import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import PageHeader from '@/components/layout/PageHeader';
import GeneralSettings from '@/components/settings/GeneralSettings';
import SettingsTabs from '@/components/settings/shared/SettingsTabs';

export const metadata = {
    title: 'Settings'
};

export default function Page() {
    return (
        <>
            <PageHeader breadcrumb={[{ text: 'Settings' }]} />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Settings" description="The server's identity and the TLS certificate of its hostname." />
                <SettingsTabs />
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <GeneralSettings />
                </ErrorBoundary>
            </div>
        </>
    );
}