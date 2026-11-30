import { Suspense } from 'react';
import RequireSession from '@/components/auth/RequireSession';
import LoadingScreen from '@/components/layout/LoadingScreen';
import Webmail from '@/components/mail/Webmail';

export const metadata = {
    title: 'Webmail'
};

export default function Page() {
    return (
        <RequireSession>
            <Suspense fallback={<LoadingScreen />}>
                <Webmail />
            </Suspense>
        </RequireSession>
    );
}