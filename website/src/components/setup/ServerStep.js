'use client';

import { useFormik } from 'formik';
import { InfoIcon } from 'lucide-react';
import { useEffect } from 'react';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import StepActions from '@/components/setup/StepActions';
import { Alert, AlertDescription, AlertTitle } from '@/components/shadcn/alert';
import { Skeleton } from '@/components/shadcn/skeleton';
import requestAPI from '@/util/requestAPI';
import { useQuery } from '@tanstack/react-query';

const schema = yup.object({
    hostname: yup.string().trim().lowercase().matches(/^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}$/, 'Enter a full hostname, such as mail.example.com').required('Enter the server hostname'),
    public_ipv4: yup.string().trim().matches(/^(\d{1,3}\.){3}\d{1,3}$/, 'Enter an IPv4 address, such as 203.0.113.10').required('Enter the server\'s public IPv4 address'),
    public_ipv6: yup.string().trim(),
    acme_email: yup.string().trim().email('Enter a valid email address')
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function ServerStep({ code, value, onBack, onNext }) {
    const network = useQuery({
        queryKey: ['setup', 'network'],
        queryFn: () => requestAPI('/api/setup/network', { method: 'POST', body: { code } }),
        staleTime: Infinity,
        throwOnError: false
    });

    const formik = useFormik({
        initialValues: value,
        validationSchema: schema,
        onSubmit: (values) => onNext(schema.cast(values))
    });

    useEffect(() => {
        if (!network.data) return;

        if (!formik.values.public_ipv4 && network.data.public_ipv4) formik.setFieldValue('public_ipv4', network.data.public_ipv4);
        if (!formik.values.public_ipv6 && network.data.public_ipv6) formik.setFieldValue('public_ipv6', network.data.public_ipv6);
    }, [network.data]);

    return (
        <form onSubmit={formik.handleSubmit} className="flex flex-col gap-6">
            <div>
                <h2 className="text-xl font-semibold tracking-tight">Describe this server</h2>
                <p className="mt-1 text-sm text-muted-foreground">Other mail servers check these details before they trust your email. You add your domains in the next part, from the dashboard.</p>
            </div>
            <FormInput
                formik={formik}
                name="hostname"
                label="Server hostname"
                placeholder="mail.example.com"
                description="The name this server introduces itself with. Usually mail. followed by your main domain."
                autoFocus
            />
            {
                network.isPending
                    ? <div className="flex flex-col gap-2">
                        <Skeleton className="h-4 w-40" />
                        <Skeleton className="h-8 w-full" />
                    </div>
                    : <div className="grid gap-6 md:grid-cols-2">
                        <FormInput formik={formik} name="public_ipv4" label="Public IPv4 address" className="font-mono" description={network.data?.public_ipv4 ? 'Detected automatically.' : 'Could not be detected; enter it yourself.'} />
                        <FormInput formik={formik} name="public_ipv6" label="Public IPv6 address" className="font-mono" description="Optional. Leave empty if unsure." />
                    </div>
            }
            <FormInput
                formik={formik}
                name="acme_email"
                label="Email for certificate notices"
                type="email"
                placeholder="you@example.com"
                description="Optional. Let's Encrypt may use it to tell you about problems with your TLS certificates."
            />
            {
                formik.values.hostname && formik.values.public_ipv4
                    ? <Alert>
                        <InfoIcon />
                        <AlertTitle>Two things to set up with your providers</AlertTitle>
                        <AlertDescription>
                            <ul className="mt-1 list-disc space-y-1 pl-4">
                                <li>An <strong>A record</strong> at your DNS provider for <code className="font-mono">{formik.values.hostname}</code> pointing to <code className="font-mono">{formik.values.public_ipv4}</code>.</li>
                                <li><strong>Reverse DNS</strong> (PTR) for <code className="font-mono">{formik.values.public_ipv4}</code> set to <code className="font-mono">{formik.values.hostname}</code>, at your hosting provider.</li>
                            </ul>
                            {
                                network.data?.reverse_dns
                                    ? <p className="mt-2">Reverse DNS for this address is currently <code className="font-mono">{network.data.reverse_dns}</code>.</p>
                                    : null
                            }
                        </AlertDescription>
                    </Alert>
                    : null
            }
            <StepActions onBack={onBack} />
        </form>
    );
}