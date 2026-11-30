'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { useRouter } from 'next/navigation';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    name: yup.string().trim().lowercase().matches(/^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z0-9-]{2,}$/, 'Enter a domain name, such as example.com').required('Enter a domain name')
}).noUnknown('Cannot contain any unknown keys').required('Required');

// CreateDomainDialog adds a domain and opens its page, where its setup continues
export default function CreateDomainDialog({ open, onOpenChange }) {
    const router = useRouter();
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: { name: '' },
        validationSchema: schema,
        onSubmit: async (values, { setFieldError, resetForm }) => {
            try {
                const domain = await requestAPI('/api/domains', { method: 'POST', body: schema.cast(values) });

                await queryClient.invalidateQueries({ queryKey: ['domains'] });
                await queryClient.invalidateQueries({ queryKey: ['overview'] });

                toast.success(`${domain.name} was added`);
                resetForm();
                onOpenChange(false);
                router.push(`/domain/setup?id=${domain.id}`);
            } catch (error) {
                setFieldError('name', error.message);
            }
        }
    });

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent>
                <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                    <DialogHeader>
                        <DialogTitle>Add a domain</DialogTitle>
                        <DialogDescription>Enter a domain you own. Next, Mailstead shows the DNS records to add at your DNS provider.</DialogDescription>
                    </DialogHeader>
                    <FormInput formik={formik} name="name" label="Domain name" placeholder="example.com" autoComplete="off" autoFocus description="Without www or mail. in front: use example.com for addresses like you@example.com." />
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            Add Domain
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}