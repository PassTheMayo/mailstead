'use client';

import { ErrorBoundary } from 'react-error-boundary';
import ErrorCard from '@/components/ErrorCard';
import HostnameCertificateCard from '@/components/settings/HostnameCertificateCard';
import ServerSettingsCard from '@/components/settings/ServerSettingsCard';
import { Skeleton } from '@/components/shadcn/skeleton';
import useSettings from '@/hooks/useSettings';

// GeneralSettings are the server's identity and the TLS certificate of its hostname
export default function GeneralSettings() {
    const settings = useSettings();

    if (!settings.data) {
        return (
            <div className="grid gap-6 lg:grid-cols-2">
                {[0, 1].map((index) => <Skeleton key={index} className="h-64 rounded-xl" />)}
            </div>
        );
    }

    return (
        <div className="grid items-start gap-6 lg:grid-cols-2">
            <ErrorBoundary FallbackComponent={ErrorCard}>
                <ServerSettingsCard settings={settings.data} />
            </ErrorBoundary>
            <ErrorBoundary FallbackComponent={ErrorCard}>
                <HostnameCertificateCard settings={settings.data} />
            </ErrorBoundary>
        </div>
    );
}