import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import MailboxesList from '@/components/domain/mailboxes/MailboxesList';
import DomainContent from '@/components/domain/shared/DomainContent';
import DomainPageHeader from '@/components/domain/shared/DomainPageHeader';

export const metadata = {
    title: 'Mailboxes'
};

export default function Page() {
    return (
        <>
            <DomainPageHeader page="Mailboxes" />
            <div className="container flex flex-col gap-6 py-6">
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <DomainContent description="The email addresses of this domain, each with its own sign-in.">
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <MailboxesList />
                        </ErrorBoundary>
                    </DomainContent>
                </ErrorBoundary>
            </div>
        </>
    );
}