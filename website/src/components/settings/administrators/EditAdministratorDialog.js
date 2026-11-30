'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import requestAPI from '@/util/requestAPI';
import userName from '@/util/userName';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    first_name: yup.string().trim().max(50, 'Use at most 50 characters').required('Enter a first name'),
    last_name: yup.string().trim().max(50, 'Use at most 50 characters').required('Enter a last name')
}).noUnknown('Cannot contain any unknown keys').required('Required');

// EditAdministratorDialog changes an administrator's first and last name
export default function EditAdministratorDialog({ user, onOpenChange }) {
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { first_name: user?.first_name ?? '', last_name: user?.last_name ?? '' },
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values) => {
            try {
                const updated = await requestAPI(`/api/users/${user.id}`, { method: 'PATCH', body: schema.cast(values) });

                await Promise.all([
                    queryClient.invalidateQueries({ queryKey: ['users'] }),
                    queryClient.invalidateQueries({ queryKey: ['auth'] })
                ]);

                toast.success(`${userName(updated)} was updated`);
                onOpenChange(false);
            } catch (error) {
                toast.error(error.message);
            }
        }
    });

    return (
        <Dialog open={user !== null} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Edit {userName(user)}</DialogTitle>
                        <DialogDescription>The name shown for this administrator. They still sign in as {user?.username}.</DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-5 md:grid-cols-2">
                        <FormInput formik={formik} name="first_name" label="First name" autoComplete="off" autoFocus />
                        <FormInput formik={formik} name="last_name" label="Last name" autoComplete="off" />
                    </div>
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