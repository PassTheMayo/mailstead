'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { useRouter } from 'next/navigation';
import { useEffect } from 'react';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import Logo from '@/components/Logo';
import LoadingScreen from '@/components/layout/LoadingScreen';
import { Alert, AlertDescription } from '@/components/shadcn/alert';
import { Button } from '@/components/shadcn/button';
import { Card, CardContent } from '@/components/shadcn/card';
import useSession from '@/hooks/useSession';
import useStatus from '@/hooks/useStatus';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    username: yup.string().trim().required('Enter your username or email address'),
    password: yup.string().required('Enter your password')
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function LoginForm() {
    const router = useRouter();
    const queryClient = useQueryClient();
    const status = useStatus();
    const session = useSession({ enabled: status.data?.configured === true });

    const formik = useFormik({
        initialValues: { username: '', password: '' },
        validationSchema: schema,
        onSubmit: async (values, { setStatus }) => {
            setStatus(null);

            try {
                const result = await requestAPI('/api/auth/login', { method: 'POST', body: { username: values.username.trim(), password: values.password } });

                await queryClient.invalidateQueries({ queryKey: ['auth'] });

                router.replace(result.kind === 'mailbox' ? '/mail' : '/');
            } catch (error) {
                setStatus(error.message);
            }
        }
    });

    useEffect(() => {
        if (status.data && !status.data.configured) router.replace('/setup');
        else if (session.data) router.replace(session.data.kind === 'mailbox' ? '/mail' : '/');
    }, [status.data, session.data, router]);

    if (!status.data || !status.data.configured || session.isPending || session.data) return <LoadingScreen />;

    return (
        <div className="flex min-h-svh flex-col items-center justify-center gap-8 bg-muted/40 p-4">
            <Logo />
            <Card className="w-full max-w-sm">
                <CardContent className="p-6">
                    <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                        <div>
                            <h1 className="text-lg font-semibold tracking-tight">Sign in</h1>
                            <p className="mt-1 text-sm text-muted-foreground">Administrators use their username. To read your email, use your email address.</p>
                        </div>
                        {
                            formik.status
                                ? <Alert variant="destructive" className="border-destructive/40 bg-destructive/5">
                                    <AlertDescription>{formik.status}</AlertDescription>
                                </Alert>
                                : null
                        }
                        <FormInput formik={formik} name="username" label="Username or email" autoComplete="username" autoFocus />
                        <FormInput formik={formik} name="password" label="Password" type="password" autoComplete="current-password" />
                        <Button type="submit" size="lg" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            Sign in
                        </Button>
                    </form>
                </CardContent>
            </Card>
            <p className="text-xs text-muted-foreground">Mailstead {status.data.version}</p>
        </div>
    );
}