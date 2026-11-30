'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import PasswordInput from '@/components/PasswordInput';
import MailboxZoneField from '@/components/domain/mailboxes/MailboxZoneField';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    name: yup.string().trim().max(100, 'Use at most 100 characters'),
    password: yup.string().min(8, 'Use at least 8 characters').max(72, 'Use at most 72 characters'),
    zone_id: yup.string()
}).noUnknown('Cannot contain any unknown keys').required('Required');

// EditMailboxDialog changes a mailbox's display name and zone, and its password when a new one is entered
export default function EditMailboxDialog({ mailbox, zones, onOpenChange }) {
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { name: mailbox?.name ?? '', password: '', zone_id: mailbox?.zone_id ?? '' },
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values) => {
            const { name, password, zone_id } = schema.cast(values);

            try {
                await requestAPI(`/api/mailboxes/${mailbox.id}`, { method: 'PATCH', body: password ? { name, password, zone_id } : { name, zone_id } });
                await queryClient.invalidateQueries({ queryKey: ['domains'] });

                toast.success(password ? `${mailbox.address} has a new password` : `${mailbox.address} was updated`);
                onOpenChange(false);
            } catch (error) {
                toast.error(error.message);
            }
        }
    });

    return (
        <Dialog open={mailbox !== null} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Edit {mailbox?.address}</DialogTitle>
                        <DialogDescription>Leave the password empty to keep the current one. A new password signs the mailbox out of webmail.</DialogDescription>
                    </DialogHeader>
                    <FormInput formik={formik} name="name" label="Display name" />
                    <PasswordInput formik={formik} name="password" label="New password" autoComplete="new-password" />
                    <MailboxZoneField formik={formik} zones={zones} />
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