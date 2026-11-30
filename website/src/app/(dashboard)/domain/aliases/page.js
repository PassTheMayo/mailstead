import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import AliasesList from '@/components/domain/aliases/AliasesList';
import DomainContent from '@/components/domain/shared/DomainContent';
import DomainPageHeader from '@/components/domain/shared/DomainPageHeader';

export const metadata = {
    title: 'Aliases'
};

export default function Page() {
    return (
        <>
            <DomainPageHeader page="Aliases" />
            <div className="container flex flex-col gap-6 py-6">
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <DomainContent description="Extra addresses whose email goes on to mailboxes here or to addresses elsewhere.">
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <AliasesList />
                        </ErrorBoundary>
                    </DomainContent>
                </ErrorBoundary>
            </div>
        </>
    );
}