import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import APIKeysList from '@/components/domain/api-keys/APIKeysList';
import APIUsageCard from '@/components/domain/api-keys/APIUsageCard';
import SMTPUsageCard from '@/components/domain/api-keys/SMTPUsageCard';
import DomainContent from '@/components/domain/shared/DomainContent';
import DomainPageHeader from '@/components/domain/shared/DomainPageHeader';

export const metadata = {
    title: 'API Keys'
};

export default function Page() {
    return (
        <>
            <DomainPageHeader page="API keys" />
            <div className="container flex flex-col gap-6 py-6">
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <DomainContent description="Let your own apps send email from this domain.">
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <APIKeysList />
                        </ErrorBoundary>
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <APIUsageCard />
                        </ErrorBoundary>
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <SMTPUsageCard />
                        </ErrorBoundary>
                    </DomainContent>
                </ErrorBoundary>
            </div>
        </>
    );
}