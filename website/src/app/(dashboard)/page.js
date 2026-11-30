import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import PageHeader from '@/components/layout/PageHeader';
import Overview from '@/components/overview/Overview';

export const metadata = {
    title: 'Overview'
};

export default function Page() {
    return (
        <>
            <PageHeader breadcrumb={[{ text: 'Overview' }]} />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Overview" description="How your mail server is doing at a glance." />
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <Overview />
                </ErrorBoundary>
            </div>
        </>
    );
}