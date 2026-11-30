'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormTextarea from '@/components/FormTextarea';
import LocalPartInput from '@/components/domain/shared/LocalPartInput';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import useDomain from '@/hooks/useDomain';
import addressListSchema from '@/util/addressListSchema';
import localPartSchema from '@/util/localPartSchema';
import requestAPI from '@/util/requestAPI';
import splitAddresses from '@/util/splitAddresses';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    local_part: localPartSchema.required('Enter the address'),
    destinations: addressListSchema.required('Add at least one address')
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function CreateAliasDialog({ open, onOpenChange }) {
    const { id } = useDomain();
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { local_part: '', destinations: '' },
        validationSchema: schema,
        onSubmit: async (values, { setFieldError, resetForm }) => {
            const { local_part, destinations } = schema.cast(values);

            try {
                const alias = await requestAPI(`/api/domains/${id}/aliases`, { method: 'POST', body: { local_part, destinations: splitAddresses(destinations) } });

                await queryClient.invalidateQueries({ queryKey: ['domains', id, 'aliases'] });

                toast.success(`${alias.address} was created`);
                resetForm();
                onOpenChange(false);
            } catch (error) {
                if (error.status === 409) {
                    setFieldError('local_part', error.message);
                } else if (error.status === 400) {
                    setFieldError('destinations', error.message);
                } else {
                    toast.error(error.message);
                }
            }
        }
    });

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Create an alias</DialogTitle>
                        <DialogDescription>An alias has no mailbox of its own. Its email goes on to the addresses you choose.</DialogDescription>
                    </DialogHeader>
                    <LocalPartInput formik={formik} placeholder="sales" autoFocus />
                    <FormTextarea
                        formik={formik}
                        name="destinations"
                        label="Send email on to"
                        placeholder={'you@example.com\nsomeone@gmail.com'}
                        description="One address per line: mailboxes and aliases on this server, or addresses elsewhere to forward the email to."
                    />
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            Create Alias
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}