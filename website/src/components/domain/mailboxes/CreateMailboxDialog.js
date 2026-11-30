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
import { Field, FieldError, FieldLabel } from '@/components/shadcn/field';
import { InputGroup, InputGroupAddon, InputGroupInput, InputGroupText } from '@/components/shadcn/input-group';
import useDomain from '@/hooks/useDomain';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    local_part: yup.string().trim().lowercase().max(64, 'Use at most 64 characters').matches(/^[a-z0-9_+-]+(\.[a-z0-9_+-]+)*$/, 'Use letters, digits and . _ - +, without a dot at the start or end').required('Enter the address'),
    name: yup.string().trim().max(100, 'Use at most 100 characters'),
    password: yup.string().min(8, 'Use at least 8 characters').max(72, 'Use at most 72 characters').required('Choose a password'),
    zone_id: yup.string()
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function CreateMailboxDialog({ zones, open, onOpenChange }) {
    const { id, data: domain } = useDomain();
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { local_part: '', name: '', password: '', zone_id: '' },
        validationSchema: schema,
        onSubmit: async (values, { setFieldError, resetForm }) => {
            try {
                const mailbox = await requestAPI(`/api/domains/${id}/mailboxes`, { method: 'POST', body: schema.cast(values) });

                await Promise.all([
                    queryClient.invalidateQueries({ queryKey: ['domains'] }),
                    queryClient.invalidateQueries({ queryKey: ['mail', 'mailboxes'] }),
                    queryClient.invalidateQueries({ queryKey: ['overview'] })
                ]);

                toast.success(`${mailbox.address} was created`);
                resetForm();
                onOpenChange(false);
            } catch (error) {
                setFieldError('local_part', error.message);
            }
        }
    });

    const localPartError = formik.touched.local_part && formik.errors.local_part;

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Create a mailbox</DialogTitle>
                        <DialogDescription>A mailbox can receive and send email, in webmail or any email app.</DialogDescription>
                    </DialogHeader>
                    <Field data-invalid={Boolean(localPartError)}>
                        <FieldLabel htmlFor="local_part">Email address</FieldLabel>
                        <InputGroup>
                            <InputGroupInput
                                id="local_part"
                                name="local_part"
                                value={formik.values.local_part}
                                onChange={formik.handleChange}
                                onBlur={formik.handleBlur}
                                aria-invalid={Boolean(localPartError)}
                                placeholder="support"
                                autoComplete="off"
                                autoFocus
                            />
                            <InputGroupAddon align="inline-end">
                                <InputGroupText>@{domain.name}</InputGroupText>
                            </InputGroupAddon>
                        </InputGroup>
                        {
                            localPartError
                                ? <FieldError>{localPartError}</FieldError>
                                : null
                        }
                    </Field>
                    <FormInput formik={formik} name="name" label="Display name" placeholder="Support Team" description="Optional. Shown to people you send email to." />
                    <PasswordInput formik={formik} name="password" label="Password" autoComplete="new-password" description="Used to sign in to webmail and email apps." />
                    <MailboxZoneField formik={formik} zones={zones} />
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            Create Mailbox
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}