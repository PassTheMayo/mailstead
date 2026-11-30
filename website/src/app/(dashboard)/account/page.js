import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import PageTitle from '@/components/PageTitle';
import PageHeader from '@/components/layout/PageHeader';
import ChangePasswordCard from '@/components/account/ChangePasswordCard';

export const metadata = {
    title: 'Account'
};

export default function Page() {
    return (
        <>
            <PageHeader breadcrumb={[{ text: 'Account' }]} />
            <div className="container flex flex-col gap-6 py-6">
                <PageTitle title="Account" description="Your own sign-in to this dashboard." />
                <div className="grid items-start gap-6 lg:grid-cols-2">
                    <ErrorBoundary FallbackComponent={ErrorCard}>
                        <ChangePasswordCard />
                    </ErrorBoundary>
                </div>
            </div>
        </>
    );
}