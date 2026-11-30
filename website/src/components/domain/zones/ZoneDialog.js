'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import useDomain from '@/hooks/useDomain';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    name: yup.string().trim().max(50, 'Use at most 50 characters').required('Give the zone a name'),
    hostname: yup.string().trim().lowercase().matches(/^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z0-9-]{2,}$/, 'Enter a hostname, such as mta2.example.com').required('Enter the hostname'),
    ipv4: yup.string().trim().matches(/^(\d{1,3}\.){3}\d{1,3}$/, 'Enter an IPv4 address, such as 203.0.113.5').required('Enter the IPv4 address'),
    ipv6: yup.string().trim().matches(/^[0-9a-fA-F:]+$/, { message: 'Enter an IPv6 address, or leave it empty', excludeEmptyString: true })
}).noUnknown('Cannot contain any unknown keys').required('Required');

// ZoneDialog creates a zone, or edits zone when given one
export default function ZoneDialog({ zone = null, open, onOpenChange }) {
    const { id, data: domain } = useDomain();
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { name: zone?.name ?? '', hostname: zone?.hostname ?? '', ipv4: zone?.ipv4 ?? '', ipv6: zone?.ipv6 ?? '' },
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values, { resetForm }) => {
            try {
                const saved = zone
                    ? await requestAPI(`/api/zones/${zone.id}`, { method: 'PATCH', body: schema.cast(values) })
                    : await requestAPI(`/api/domains/${id}/zones`, { method: 'POST', body: schema.cast(values) });

                await queryClient.invalidateQueries({ queryKey: ['domains'] });

                toast.success(zone ? `The ${saved.name} zone was updated` : `The ${saved.name} zone was created. Add its DNS records on the Setup tab.`);
                resetForm();
                onOpenChange(false);
            } catch (error) {
                toast.error(error.message);
            }
        }
    });

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>{zone ? `Edit the ${zone.name} zone` : 'Create a zone'}</DialogTitle>
                        <DialogDescription>Mailboxes in a zone send their email from its address, so other servers judge it apart from the rest.</DialogDescription>
                    </DialogHeader>
                    <FormInput formik={formik} name="name" label="Name" placeholder="Marketing" autoComplete="off" autoFocus />
                    <FormInput
                        formik={formik}
                        name="hostname"
                        label="Hostname"
                        placeholder={`mta2.${domain.name}`}
                        autoComplete="off"
                        description="Other mail servers are greeted with it. Ask your hosting provider to set the reverse DNS of the addresses to it."
                    />
                    <div className="grid gap-5 md:grid-cols-2">
                        <FormInput formik={formik} name="ipv4" label="IPv4 address" placeholder="203.0.113.5" autoComplete="off" description="Must be assigned to this server." />
                        <FormInput formik={formik} name="ipv6" label="IPv6 address" placeholder="2001:db8::5" autoComplete="off" description="Optional." />
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            {zone ? 'Save Changes' : 'Create Zone'}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}