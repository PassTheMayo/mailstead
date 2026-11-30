'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import PasswordInput from '@/components/PasswordInput';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import requestAPI from '@/util/requestAPI';
import userName from '@/util/userName';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    first_name: yup.string().trim().max(50, 'Use at most 50 characters').required('Enter their first name'),
    last_name: yup.string().trim().max(50, 'Use at most 50 characters').required('Enter their last name'),
    username: yup.string().trim().matches(/^[a-zA-Z0-9_.-]{3,32}$/, 'Use 3 to 32 letters, digits, dots, dashes or underscores').required('Choose a username'),
    password: yup.string().min(8, 'Use at least 8 characters').max(72, 'Use at most 72 characters').required('Choose a password')
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function AddAdministratorDialog({ open, onOpenChange }) {
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { first_name: '', last_name: '', username: '', password: '' },
        validationSchema: schema,
        onSubmit: async (values, { resetForm, setFieldError }) => {
            try {
                const user = await requestAPI('/api/users', { method: 'POST', body: schema.cast(values) });

                await queryClient.invalidateQueries({ queryKey: ['users'] });

                toast.success(`${userName(user)} can now sign in`);
                resetForm();
                onOpenChange(false);
            } catch (error) {
                setFieldError('username', error.message);
            }
        }
    });

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Add an administrator</DialogTitle>
                        <DialogDescription>Administrators can manage everything on this server, including every mailbox.</DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-5 md:grid-cols-2">
                        <FormInput formik={formik} name="first_name" label="First name" autoComplete="off" autoFocus />
                        <FormInput formik={formik} name="last_name" label="Last name" autoComplete="off" />
                    </div>
                    <FormInput formik={formik} name="username" label="Username" autoComplete="off" />
                    <PasswordInput formik={formik} name="password" label="Password" autoComplete="new-password" />
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            Add Administrator
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}