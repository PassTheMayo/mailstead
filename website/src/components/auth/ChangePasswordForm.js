'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import PasswordInput from '@/components/PasswordInput';
import { Button } from '@/components/shadcn/button';
import requestAPI from '@/util/requestAPI';

const schema = yup.object({
    current_password: yup.string().required('Enter your current password'),
    new_password: yup.string().min(8, 'Use at least 8 characters').max(72, 'Use at most 72 characters').required('Choose a new password'),
    confirm_password: yup.string().oneOf([yup.ref('new_password')], 'The passwords do not match').required('Type the new password again')
}).noUnknown('Cannot contain any unknown keys').required('Required');

// ChangePasswordForm changes the password of whoever is signed in, and signs out their other sessions
export default function ChangePasswordForm({ onDone = null }) {
    const formik = useFormik({
        initialValues: { current_password: '', new_password: '', confirm_password: '' },
        validationSchema: schema,
        onSubmit: async (values, { resetForm, setFieldError }) => {
            try {
                await requestAPI('/api/auth/password', { method: 'POST', body: { current_password: values.current_password, new_password: values.new_password } });

                toast.success('Your password was changed. Other devices were signed out.');
                resetForm();
                onDone?.();
            } catch (error) {
                setFieldError('current_password', error.message);
            }
        }
    });

    return (
        <form onSubmit={formik.handleSubmit} className="flex flex-col gap-4">
            <FormInput formik={formik} name="current_password" label="Current password" type="password" autoComplete="current-password" />
            <PasswordInput formik={formik} name="new_password" label="New password" autoComplete="new-password" />
            <FormInput formik={formik} name="confirm_password" label="Confirm new password" type="password" autoComplete="new-password" />
            <Button type="submit" className="w-full md:w-auto md:self-start" disabled={formik.isSubmitting}>
                {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                Change Password
            </Button>
        </form>
    );
}