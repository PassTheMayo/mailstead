'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    name: yup.string().trim().max(100, 'Use at most 100 characters').matches(/^[^*%]*$/, 'Folder names cannot contain * or %').required('Name the folder')
}).noUnknown('Cannot contain any unknown keys').required('Required');

// FolderDialog creates a folder, or renames one when given a folder
export default function FolderDialog({ mailboxID, folder = null, open, onOpenChange }) {
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { name: folder?.name ?? '' },
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values, { resetForm, setFieldError }) => {
            try {
                if (folder) await requestAPI(`/api/mail/${mailboxID}/folders/${folder.id}`, { method: 'PATCH', body: schema.cast(values) });
                else await requestAPI(`/api/mail/${mailboxID}/folders`, { method: 'POST', body: schema.cast(values) });

                await queryClient.invalidateQueries({ queryKey: ['mail', mailboxID, 'folders'] });

                toast.success(folder ? 'The folder was renamed' : 'The folder was created');
                resetForm();
                onOpenChange(false);
            } catch (error) {
                setFieldError('name', error.message);
            }
        }
    });

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="sm:max-w-md">
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>{folder ? 'Rename folder' : 'New folder'}</DialogTitle>
                        <DialogDescription>Use a slash to put it inside another folder, such as Projects/2026.</DialogDescription>
                    </DialogHeader>
                    <FormInput formik={formik} name="name" label="Folder name" autoComplete="off" autoFocus />
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            {folder ? 'Rename Folder' : 'Create Folder'}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}