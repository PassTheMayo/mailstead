'use client';

import { useFormik } from 'formik';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import StepActions from '@/components/setup/StepActions';

const schema = yup.object({
    first_name: yup.string().trim().max(50, 'Use at most 50 characters').required('Enter your first name'),
    last_name: yup.string().trim().max(50, 'Use at most 50 characters').required('Enter your last name'),
    username: yup.string().trim().matches(/^[a-zA-Z0-9_.-]{3,32}$/, 'Use 3 to 32 letters, digits, dots, dashes or underscores').required('Choose a username'),
    password: yup.string().min(8, 'Use at least 8 characters').max(72, 'Use at most 72 characters').required('Choose a password'),
    confirm_password: yup.string().oneOf([yup.ref('password')], 'The passwords do not match').required('Type the password again')
}).noUnknown('Cannot contain any unknown keys').required('Required');

export default function AdminStep({ value, onBack, onNext }) {
    const formik = useFormik({
        initialValues: {
            first_name: value.first_name,
            last_name: value.last_name,
            username: value.username,
            password: value.password,
            confirm_password: value.password
        },
        validationSchema: schema,
        onSubmit: (values) => {
            const { first_name, last_name, username, password } = schema.cast(values);

            onNext({ first_name, last_name, username, password });
        }
    });

    return (
        <form onSubmit={formik.handleSubmit} className="flex flex-col gap-6">
            <div>
                <h2 className="text-xl font-semibold tracking-tight">Create your administrator account</h2>
                <p className="mt-1 text-sm text-muted-foreground">You sign in to this dashboard with it. You can add more administrators later.</p>
            </div>
            <div className="grid gap-6 md:grid-cols-2">
                <FormInput formik={formik} name="first_name" label="First name" autoComplete="given-name" autoFocus />
                <FormInput formik={formik} name="last_name" label="Last name" autoComplete="family-name" />
            </div>
            <FormInput formik={formik} name="username" label="Username" autoComplete="username" />
            <FormInput formik={formik} name="password" label="Password" type="password" autoComplete="new-password" description="At least 8 characters. A long passphrase is best." />
            <FormInput formik={formik} name="confirm_password" label="Confirm password" type="password" autoComplete="new-password" />
            <StepActions onBack={onBack} />
        </form>
    );
}