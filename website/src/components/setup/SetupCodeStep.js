'use client';

import { useFormik } from 'formik';
import { TerminalIcon } from 'lucide-react';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import StepActions from '@/components/setup/StepActions';
import { Alert, AlertDescription, AlertTitle } from '@/components/shadcn/alert';
import useStatus from '@/hooks/useStatus';
import requestAPI from '@/util/requestAPI';

const schema = yup.object({
    code: yup.string().trim().required('Enter the setup code')
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function SetupCodeStep({ value, onNext }) {
    const status = useStatus();

    const formik = useFormik({
        initialValues: { code: value },
        validationSchema: schema,
        onSubmit: async (values, { setFieldError }) => {
            try {
                await requestAPI('/api/setup/verify', { method: 'POST', body: { code: values.code } });

                onNext(values.code.trim());
            } catch (error) {
                setFieldError('code', error.message);
            }
        }
    });

    return (
        <form onSubmit={formik.handleSubmit} className="flex flex-col gap-6">
            <div>
                <h2 className="text-xl font-semibold tracking-tight">Welcome to Mailstead</h2>
                <p className="mt-1 text-sm text-muted-foreground">This wizard connects Mailstead to its database and creates your administrator account. It takes about two minutes.</p>
            </div>
            <Alert>
                <TerminalIcon />
                <AlertTitle>Find your setup code</AlertTitle>
                <AlertDescription>
                    <p>Mailstead printed a setup code when it started, so only you can set it up. Find it in the server&apos;s logs, or run:</p>
                    <code className="mt-1.5 block rounded-md bg-muted px-2.5 py-1.5 font-mono text-xs text-foreground">sudo cat {status.data?.setup_code_file ?? '/etc/mailstead/setup-code'}</code>
                </AlertDescription>
            </Alert>
            <FormInput formik={formik} name="code" label="Setup code" placeholder="ABCD-1234" autoComplete="off" autoFocus className="font-mono uppercase tracking-widest" />
            <StepActions submitting={formik.isSubmitting} />
        </form>
    );
}