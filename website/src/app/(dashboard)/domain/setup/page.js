import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import DomainContent from '@/components/domain/shared/DomainContent';
import DomainPageHeader from '@/components/domain/shared/DomainPageHeader';
import CertificateCard from '@/components/domain/setup/CertificateCard';
import ClientSettingsCard from '@/components/domain/setup/ClientSettingsCard';
import DNSRecordsCard from '@/components/domain/setup/DNSRecordsCard';
import SetupProgress from '@/components/domain/setup/SetupProgress';

export const metadata = {
    title: 'Setup'
};

export default function Page() {
    return (
        <>
            <DomainPageHeader page="Setup" />
            <div className="container flex flex-col gap-6 py-6">
                <ErrorBoundary FallbackComponent={ErrorCard}>
                    <DomainContent description="Connect the domain to this server and keep an eye on its setup.">
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <SetupProgress />
                        </ErrorBoundary>
                        <ErrorBoundary FallbackComponent={ErrorCard}>
                            <DNSRecordsCard />
                        </ErrorBoundary>
                        <div className="grid gap-6 lg:grid-cols-2">
                            <ErrorBoundary FallbackComponent={ErrorCard}>
                                <CertificateCard />
                            </ErrorBoundary>
                            <ErrorBoundary FallbackComponent={ErrorCard}>
                                <ClientSettingsCard />
                            </ErrorBoundary>
                        </div>
                    </DomainContent>
                </ErrorBoundary>
            </div>
        </>
    );
}