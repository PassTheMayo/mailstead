'use client';

import { useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import Logo from '@/components/Logo';
import LoadingScreen from '@/components/layout/LoadingScreen';
import AdminStep from '@/components/setup/AdminStep';
import DatabaseStep from '@/components/setup/DatabaseStep';
import ReviewStep from '@/components/setup/ReviewStep';
import ServerStep from '@/components/setup/ServerStep';
import SetupCodeStep from '@/components/setup/SetupCodeStep';
import SetupSteps from '@/components/setup/SetupSteps';
import { Card, CardContent } from '@/components/shadcn/card';
import useStatus from '@/hooks/useStatus';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const steps = [
    { title: 'Setup code', description: 'Prove this is your server' },
    { title: 'Database', description: 'Connect to MongoDB' },
    { title: 'Administrator', description: 'Your sign-in' },
    { title: 'Server', description: 'Hostname and addresses' },
    { title: 'Finish', description: 'Review and start' }
];

export default function SetupWizard() {
    const router = useRouter();
    const queryClient = useQueryClient();
    const status = useStatus();
    const [step, setStep] = useState(0);
    const [code, setCode] = useState('');
    const [database, setDatabase] = useState({ uri: 'mongodb://127.0.0.1:27017', name: 'mailstead' });
    const [admin, setAdmin] = useState({ first_name: '', last_name: '', username: '', password: '' });
    const [server, setServer] = useState({ hostname: '', public_ipv4: '', public_ipv6: '', acme_email: '' });

    useEffect(() => {
        if (status.data?.configured) router.replace('/login');
    }, [status.data, router]);

    if (!status.data || status.data.configured) return <LoadingScreen />;

    const finish = async () => {
        await requestAPI('/api/setup/complete', { method: 'POST', body: { code, database, admin, server } });

        queryClient.setQueryData(['status'], { ...status.data, configured: true });
        await queryClient.invalidateQueries({ queryKey: ['auth'] });

        router.replace('/');
    };

    return (
        <div className="flex min-h-svh flex-col bg-muted/40 lg:flex-row">
            <aside className="flex flex-col gap-8 border-b p-6 lg:w-80 lg:border-r lg:border-b-0 lg:p-8">
                <Logo />
                <div className="hidden lg:block">
                    <SetupSteps steps={steps} current={step} />
                </div>
                <div className="text-sm text-muted-foreground lg:hidden">Step {step + 1} of {steps.length}: {steps[step].title}</div>
            </aside>
            <main className="flex flex-1 items-start justify-center p-4 md:p-10 lg:items-center">
                <Card className="w-full max-w-xl">
                    <CardContent className="p-6 md:p-8">
                        {step === 0 ? <SetupCodeStep value={code} onNext={(value) => { setCode(value); setStep(1); }} /> : null}
                        {step === 1 ? <DatabaseStep code={code} value={database} onBack={() => setStep(0)} onNext={(value) => { setDatabase(value); setStep(2); }} /> : null}
                        {step === 2 ? <AdminStep value={admin} onBack={() => setStep(1)} onNext={(value) => { setAdmin(value); setStep(3); }} /> : null}
                        {step === 3 ? <ServerStep code={code} value={server} onBack={() => setStep(2)} onNext={(value) => { setServer(value); setStep(4); }} /> : null}
                        {step === 4 ? <ReviewStep values={{ database, admin, server }} onBack={() => setStep(3)} onFinish={finish} /> : null}
                    </CardContent>
                </Card>
            </main>
        </div>
    );
}