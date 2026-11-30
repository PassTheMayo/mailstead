'use client';

import { useFormik } from 'formik';
import { Loader2Icon, ServerIcon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import IconCard from '@/components/IconCard';
import { Button } from '@/components/shadcn/button';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    hostname: yup.string().trim().lowercase().matches(/^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}$/, 'Enter a full hostname, such as mail.example.com').required('Enter the server hostname'),
    public_ipv4: yup.string().trim().matches(/^(\d{1,3}\.){3}\d{1,3}$/, 'Enter an IPv4 address').required('Enter the public IPv4 address'),
    public_ipv6: yup.string().trim(),
    acme_email: yup.string().trim().email('Enter a valid email address')
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function ServerSettingsCard({ settings }) {
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: {
            hostname: settings.hostname,
            public_ipv4: settings.public_ipv4,
            public_ipv6: settings.public_ipv6,
            acme_email: settings.acme_email
        },
        validationSchema: schema,
        onSubmit: async (values, { resetForm }) => {
            try {
                const result = await requestAPI('/api/settings', { method: 'PATCH', body: schema.cast(values) });

                queryClient.setQueryData(['settings'], result);
                queryClient.invalidateQueries({ queryKey: ['domains'] });
                resetForm({ values: schema.cast(values) });
                toast.success('The server settings were saved');
            } catch (error) {
                toast.error(error.message);
            }
        }
    });

    return (
        <IconCard title="Server" description="How this server is known to other mail servers" icon={ServerIcon}>
            <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                <FormInput formik={formik} name="hostname" label="Hostname" description="Changing it restarts the mail services for a moment and needs a new A record and reverse DNS." />
                <div className="grid gap-5 md:grid-cols-2">
                    <FormInput formik={formik} name="public_ipv4" label="Public IPv4 address" className="font-mono" />
                    <FormInput formik={formik} name="public_ipv6" label="Public IPv6 address" className="font-mono" description="Optional" />
                </div>
                <FormInput formik={formik} name="acme_email" label="Email for certificate notices" type="email" description="Optional" />
                <Button type="submit" className="w-full md:w-auto md:self-start" disabled={!formik.dirty || formik.isSubmitting}>
                    {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                    Save Changes
                </Button>
            </form>
        </IconCard>
    );
}