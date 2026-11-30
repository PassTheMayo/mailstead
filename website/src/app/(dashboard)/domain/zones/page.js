import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import DomainContent from '@/components/domain/shared/DomainContent';
import DomainPageHeader from '@/components/domain/shared/DomainPageHeader';
import ZonesList from '@/components/domain/zones/ZonesList';

export const metadata = {
    title: 'Zones'
};

export default function Page() {
    return (
        <>
            <DomainPageHeader page="Zones" />
            <div className="container flex flex-col gap-6 py-6">
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <DomainContent description="Send mailboxes' email from their own addresses, so one being blocklisted cannot hold back the rest.">
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <ZonesList />
                        </ErrorBoundary>
                    </DomainContent>
                </ErrorBoundary>
            </div>
        </>
    );
}