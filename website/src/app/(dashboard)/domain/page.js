import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import DomainOverview from '@/components/domain/DomainOverview';
import DomainContent from '@/components/domain/shared/DomainContent';
import DomainPageHeader from '@/components/domain/shared/DomainPageHeader';

export const metadata = {
    title: 'Domain'
};

export default function Page() {
    return (
        <>
            <DomainPageHeader />
            <div className="container flex flex-col gap-6 py-6">
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <DomainContent description="How this domain's email is doing.">
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <DomainOverview />
                        </ErrorBoundary>
                    </DomainContent>
                </ErrorBoundary>
            </div>
        </>
    );
}