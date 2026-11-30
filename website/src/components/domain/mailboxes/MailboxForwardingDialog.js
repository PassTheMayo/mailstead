'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormTextarea from '@/components/FormTextarea';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import { Field, FieldContent, FieldDescription, FieldLabel } from '@/components/shadcn/field';
import { Switch } from '@/components/shadcn/switch';
import addressListSchema from '@/util/addressListSchema';
import requestAPI from '@/util/requestAPI';
import splitAddresses from '@/util/splitAddresses';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    addresses: addressListSchema,
    keep_copy: yup.boolean()
}).noUnknown('Cannot contain any unknown keys').required('Required');

// MailboxForwardingDialog chooses the addresses a mailbox forwards its email to, and whether it keeps a copy. Clearing
// the addresses turns forwarding off.
export default function MailboxForwardingDialog({ mailbox, onOpenChange }) {
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { addresses: mailbox?.forwarding?.addresses.join('\n') ?? '', keep_copy: mailbox?.forwarding?.keep_copy ?? true },
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values, { setFieldError }) => {
            const addresses = splitAddresses(values.addresses);

            try {
                await requestAPI(`/api/mailboxes/${mailbox.id}`, { method: 'PATCH', body: { forwarding: { addresses, keep_copy: values.keep_copy } } });
                await queryClient.invalidateQueries({ queryKey: ['domains'] });

                toast.success(addresses.length > 0 ? `${mailbox.address} now forwards its email` : `${mailbox.address} no longer forwards its email`);
                onOpenChange(false);
            } catch (error) {
                if (error.status === 400) {
                    setFieldError('addresses', error.message);
                } else {
                    toast.error(error.message);
                }
            }
        }
    });

    const forwarding = splitAddresses(formik.values.addresses).length > 0;

    return (
        <Dialog open={mailbox !== null} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Forwarding for {mailbox?.address}</DialogTitle>
                        <DialogDescription>Send a copy of every email this mailbox receives on to other addresses. Leave the addresses empty to stop forwarding.</DialogDescription>
                    </DialogHeader>
                    <FormTextarea
                        formik={formik}
                        name="addresses"
                        label="Forward email to"
                        placeholder="someone@gmail.com"
                        description="One address per line. Email that lands in Junk is not forwarded."
                        autoFocus
                    />
                    <Field orientation="horizontal" data-disabled={!forwarding}>
                        <FieldContent>
                            <FieldLabel htmlFor="keep_copy">Keep a copy in this mailbox</FieldLabel>
                            <FieldDescription>When off, forwarded email is not stored here.</FieldDescription>
                        </FieldContent>
                        <Switch
                            id="keep_copy"
                            checked={formik.values.keep_copy}
                            onCheckedChange={(checked) => formik.setFieldValue('keep_copy', checked)}
                            disabled={!forwarding}
                        />
                    </Field>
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