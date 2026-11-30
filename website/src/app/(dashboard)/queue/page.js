import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import PageHeader from '@/components/layout/PageHeader';
import QueueList from '@/components/queue/QueueList';

export const metadata = {
    title: 'Queue'
};

export default function Page() {
    return (
        <>
            <PageHeader breadcrumb={[{ text: 'Queue' }]} />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Queue" description="Email waiting to be delivered to other servers, and how its delivery went." />
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <QueueList />
                </ErrorBoundary>
            </div>
        </>
    );
}