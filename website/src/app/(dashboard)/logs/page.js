import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import PageHeader from '@/components/layout/PageHeader';
import MailLog from '@/components/logs/MailLog';

export const metadata = {
    title: 'Mail Log'
};

export default function Page() {
    return (
        <>
            <PageHeader breadcrumb={[{ text: 'Mail log' }]} />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Mail log" description="Every email received, rejected, sent or bounced in the last 30 days." />
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <MailLog />
                </ErrorBoundary>
            </div>
        </>
    );
}