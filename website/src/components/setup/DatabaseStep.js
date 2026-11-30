'use client';

import { useFormik } from 'formik';
import { CircleCheckIcon, DatabaseIcon, Loader2Icon } from 'lucide-react';
import { useState } from 'react';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import StepActions from '@/components/setup/StepActions';
import { Alert, AlertDescription, AlertTitle } from '@/components/shadcn/alert';
import { Button } from '@/components/shadcn/button';
import requestAPI from '@/util/requestAPI';

const schema = yup.object({
    uri: yup.string().trim().matches(/^mongodb(\+srv)?:\/\//, 'Start with mongodb:// or mongodb+srv://').required('Enter the connection string'),
    name: yup.string().trim().matches(/^[^/\\. "$]+$/, 'Use letters, digits, - and _ only').required('Enter a database name')
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function DatabaseStep({ code, value, onBack, onNext }) {
    const [tested, setTested] = useState(null);
    const [testing, setTesting] = useState(false);
    const [testError, setTestError] = useState(null);

    const formik = useFormik({
        initialValues: value,
        validationSchema: schema,
        onSubmit: (values) => onNext({ uri: values.uri.trim(), name: values.name.trim() })
    });

    const isTested = tested !== null && tested.uri === formik.values.uri && tested.name === formik.values.name;

    const test = async () => {
        const errors = await formik.validateForm();

        formik.setTouched({ uri: true, name: true });

        if (Object.keys(errors).length > 0) return;

        setTesting(true);
        setTestError(null);

        try {
            await requestAPI('/api/setup/database', { method: 'POST', body: { code, database: { uri: formik.values.uri.trim(), name: formik.values.name.trim() } } });

            setTested({ uri: formik.values.uri, name: formik.values.name });
        } catch (error) {
            setTested(null);
            setTestError(error.message);
        } finally {
            setTesting(false);
        }
    };

    return (
        <form onSubmit={formik.handleSubmit} className="flex flex-col gap-6">
            <div>
                <h2 className="text-xl font-semibold tracking-tight">Connect the database</h2>
                <p className="mt-1 text-sm text-muted-foreground">Mailstead keeps domains, mailboxes and email in MongoDB. If MongoDB runs on this server with the default settings, the values below already work.</p>
            </div>
            <FormInput
                formik={formik}
                name="uri"
                label="Connection string"
                description="Include the username and password if your MongoDB requires them: mongodb://user:password@host:27017"
                className="font-mono"
                autoComplete="off"
            />
            <FormInput formik={formik} name="name" label="Database name" description="Created automatically if it does not exist yet." className="font-mono" autoComplete="off" />
            <div className="flex flex-col gap-3">
                <Button type="button" variant="outline" onClick={test} disabled={testing} className="w-full md:w-auto md:self-start">
                    {testing ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : <DatabaseIcon data-icon="inline-start" />}
                    Test connection
                </Button>
                {
                    isTested
                        ? <Alert className="border-success/40 bg-success/5">
                            <CircleCheckIcon className="text-success" />
                            <AlertTitle>Connected</AlertTitle>
                            <AlertDescription>Mailstead can reach the database. Continue to the next step.</AlertDescription>
                        </Alert>
                        : null
                }
                {
                    testError
                        ? <Alert variant="destructive" className="border-destructive/40 bg-destructive/5">
                            <DatabaseIcon />
                            <AlertTitle>Could not connect</AlertTitle>
                            <AlertDescription className="break-all">{testError}</AlertDescription>
                        </Alert>
                        : null
                }
            </div>
            <StepActions onBack={onBack} disabled={!isTested} submitLabel={isTested ? 'Continue' : 'Test the connection to continue'} />
        </form>
    );
}