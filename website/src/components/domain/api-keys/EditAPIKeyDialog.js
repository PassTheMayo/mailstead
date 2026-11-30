'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import AllowedIPsField from '@/components/domain/shared/AllowedIPsField';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import useDomain from '@/hooks/useDomain';
import ipListSchema from '@/util/ipListSchema';
import requestAPI from '@/util/requestAPI';
import splitAddresses from '@/util/splitAddresses';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    name: yup.string().trim().max(64, 'Use at most 64 characters').required('Name the key, such as the app that uses it'),
    allowed_ips: ipListSchema
}).noUnknown('Cannot contain any unknown keys').required('Required');

// EditAPIKeyDialog changes an API key's name and the addresses it may be used from, without changing the key itself
export default function EditAPIKeyDialog({ apiKey, onOpenChange }) {
    const { id } = useDomain();
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { name: apiKey?.name ?? '', allowed_ips: apiKey?.allowed_ips?.join('\n') ?? '' },
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values) => {
            const { name, allowed_ips } = schema.cast(values);

            try {
                await requestAPI(`/api/api-keys/${apiKey.id}`, { method: 'PATCH', body: { name, allowed_ips: splitAddresses(allowed_ips) } });
                await queryClient.invalidateQueries({ queryKey: ['domains', id, 'api-keys'] });

                toast.success(`The ${name} key was updated`);
                onOpenChange(false);
            } catch (error) {
                toast.error(error.message);
            }
        }
    });

    return (
        <Dialog open={apiKey !== null} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Edit the {apiKey?.name} key</DialogTitle>
                        <DialogDescription>Apps keep using the same key. The allowed addresses apply to the REST API and SMTP.</DialogDescription>
                    </DialogHeader>
                    <FormInput formik={formik} name="name" label="Name" autoComplete="off" />
                    <AllowedIPsField formik={formik} name="allowed_ips" label="Allowed IP addresses" autoFocus />
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            Save Changes
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}