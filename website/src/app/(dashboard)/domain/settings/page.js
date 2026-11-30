import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import CatchAllCard from '@/components/domain/settings/CatchAllCard';
import DeleteDomainCard from '@/components/domain/settings/DeleteDomainCard';
import DomainContent from '@/components/domain/shared/DomainContent';
import DomainPageHeader from '@/components/domain/shared/DomainPageHeader';

export const metadata = {
    title: 'Domain Settings'
};

export default function Page() {
    return (
        <>
            <DomainPageHeader page="Settings" />
            <div className="container flex flex-col gap-6 py-6">
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <DomainContent description="Choose how this domain handles email and remove it when you no longer need it.">
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <CatchAllCard />
                        </ErrorBoundary>
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <DeleteDomainCard />
                        </ErrorBoundary>
                    </DomainContent>
                </ErrorBoundary>
            </div>
        </>
    );
}