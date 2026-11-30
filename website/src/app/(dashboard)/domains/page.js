import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import DomainsList from '@/components/domains/DomainsList';
import PageHeader from '@/components/layout/PageHeader';

export const metadata = {
    title: 'Domains'
};

export default function Page() {
    return (
        <>
            <PageHeader breadcrumb={[{ text: 'Domains' }]} />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Domains" description="The domains this server receives and sends email for." />
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <DomainsList />
                </ErrorBoundary>
            </div>
        </>
    );
}