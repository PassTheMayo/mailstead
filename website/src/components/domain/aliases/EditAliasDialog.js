'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormTextarea from '@/components/FormTextarea';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import useDomain from '@/hooks/useDomain';
import addressListSchema from '@/util/addressListSchema';
import requestAPI from '@/util/requestAPI';
import splitAddresses from '@/util/splitAddresses';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    destinations: addressListSchema.required('Add at least one address')
}).noUnknown('Cannot contain any unknown keys').required('Required');

// EditAliasDialog changes where an alias sends its email on to
export default function EditAliasDialog({ alias, onOpenChange }) {
    const { id } = useDomain();
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { destinations: alias?.destinations.join('\n') ?? '' },
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values, { setFieldError }) => {
            try {
                await requestAPI(`/api/aliases/${alias.id}`, { method: 'PATCH', body: { destinations: splitAddresses(values.destinations) } });
                await queryClient.invalidateQueries({ queryKey: ['domains', id, 'aliases'] });

                toast.success(`${alias.address} was updated`);
                onOpenChange(false);
            } catch (error) {
                if (error.status === 400) {
                    setFieldError('destinations', error.message);
                } else {
                    toast.error(error.message);
                }
            }
        }
    });

    return (
        <Dialog open={alias !== null} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Edit {alias?.address}</DialogTitle>
                        <DialogDescription>Choose where email to this alias goes.</DialogDescription>
                    </DialogHeader>
                    <FormTextarea
                        formik={formik}
                        name="destinations"
                        label="Send email on to"
                        description="One address per line: mailboxes and aliases on this server, or addresses elsewhere to forward the email to."
                        autoFocus
                    />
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