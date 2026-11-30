'use client';

import { useRouter } from 'next/navigation';
import { useEffect } from 'react';
import ErrorCard from '@/components/ErrorCard';
import LoadingScreen from '@/components/layout/LoadingScreen';
import useSession from '@/hooks/useSession';
import useStatus from '@/hooks/useStatus';

// RequireSession shows its children once someone is signed in: an administrator when admin is set, or anyone for
// webmail. Everyone else is sent to set up the server, sign in, or to webmail.
export default function RequireSession({ admin = false, children }) {
    const router = useRouter();
    const status = useStatus();
    const session = useSession({ enabled: status.data?.configured === true });

    const redirect = (() => {
        if (status.data && !status.data.configured) return '/setup';
        if (session.isSuccess && !session.data) return '/login';
        if (admin && session.data?.kind === 'mailbox') return '/mail';

        return null;
    })();

    useEffect(() => {
        if (redirect) router.replace(redirect);
    }, [redirect, router]);

    if (status.error || session.error) {
        return (
            <div className="container max-w-lg py-24">
                <ErrorCard error={status.error ?? session.error} description="Mailstead could not be reached." />
            </div>
        );
    }

    if (redirect || !session.data) return <LoadingScreen />;

    return children;
}