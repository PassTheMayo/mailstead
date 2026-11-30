'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import AllowedIPsField from '@/components/domain/shared/AllowedIPsField';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import ipListSchema from '@/util/ipListSchema';
import requestAPI from '@/util/requestAPI';
import splitAddresses from '@/util/splitAddresses';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    smtp_allowed_ips: ipListSchema
}).noUnknown('Cannot contain any unknown keys').required('Required');

// MailboxSMTPAccessDialog chooses the addresses a mailbox may sign in to SMTP from to send email. Clearing them allows
// any address again.
export default function MailboxSMTPAccessDialog({ mailbox, onOpenChange }) {
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { smtp_allowed_ips: mailbox?.smtp_allowed_ips?.join('\n') ?? '' },
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values, { setFieldError }) => {
            const allowed = splitAddresses(values.smtp_allowed_ips);

            try {
                await requestAPI(`/api/mailboxes/${mailbox.id}`, { method: 'PATCH', body: { smtp_allowed_ips: allowed } });
                await queryClient.invalidateQueries({ queryKey: ['domains'] });

                toast.success(allowed.length > 0 ? `${mailbox.address} can only send over SMTP from the listed addresses` : `${mailbox.address} can send over SMTP from any address`);
                onOpenChange(false);
            } catch (error) {
                if (error.status === 400) {
                    setFieldError('smtp_allowed_ips', error.message);
                } else {
                    toast.error(error.message);
                }
            }
        }
    });

    return (
        <Dialog open={mailbox !== null} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>SMTP access for {mailbox?.address}</DialogTitle>
                        <DialogDescription>
                            Only accept SMTP sign-ins to send as this mailbox from these addresses, such as the server of an app that sends with it.
                            Webmail, IMAP and POP3 are not affected.
                        </DialogDescription>
                    </DialogHeader>
                    <AllowedIPsField formik={formik} name="smtp_allowed_ips" label="Allow SMTP sign-ins from" autoFocus />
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