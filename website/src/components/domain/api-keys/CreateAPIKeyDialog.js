'use client';

import { useFormik } from 'formik';
import { Loader2Icon, TriangleAlertIcon } from 'lucide-react';
import { useState } from 'react';
import * as yup from 'yup';
import CopyButton from '@/components/CopyButton';
import FormInput from '@/components/FormInput';
import { Alert, AlertDescription } from '@/components/shadcn/alert';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import useDomain from '@/hooks/useDomain';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const schema = yup.object({
    name: yup.string().trim().max(64, 'Use at most 64 characters').required('Name the key, such as the app that uses it')
}).noUnknown('Cannot contain any unknown keys').required('Required');

// CreateAPIKeyDialog creates an API key and shows it once, since only its hash is kept
export default function CreateAPIKeyDialog({ open, onOpenChange }) {
    const { id, data: domain } = useDomain();
    const queryClient = useQueryClient();
    const [key, setKey] = useState(null);

    const formik = useFormik({
        initialValues: { name: '' },
        validationSchema: schema,
        onSubmit: async (values, { setFieldError }) => {
            try {
                const result = await requestAPI(`/api/domains/${id}/api-keys`, { method: 'POST', body: schema.cast(values) });

                await queryClient.invalidateQueries({ queryKey: ['domains', id, 'api-keys'] });

                setKey(result.key);
            } catch (error) {
                setFieldError('name', error.message);
            }
        }
    });

    const close = (value) => {
        if (value) return;

        onOpenChange(false);
        setKey(null);
        formik.resetForm();
    };

    return (
        <Dialog open={open} onOpenChange={close}>
            <DialogContent>
                {
                    key
                        ? <div className="flex flex-col gap-5">
                            <DialogHeader>
                                <DialogTitle>Your new API key</DialogTitle>
                                <DialogDescription>It can send email from any address at {domain.name}.</DialogDescription>
                            </DialogHeader>
                            <div className="flex items-center gap-2 rounded-lg border bg-muted/50 px-3 py-2">
                                <code className="min-w-0 flex-1 font-mono text-sm break-all">{key}</code>
                                <CopyButton value={key} label="Copy key" />
                            </div>
                            <Alert>
                                <TriangleAlertIcon />
                                <AlertDescription>Copy it now. For safety, Mailstead only keeps a fingerprint of it and cannot show it again.</AlertDescription>
                            </Alert>
                            <DialogFooter>
                                <Button onClick={() => close(false)}>Done</Button>
                            </DialogFooter>
                        </div>
                        : <form onSubmit={formik.handleSubmit} className="flex flex-col gap-5">
                            <DialogHeader>
                                <DialogTitle>Create an API key</DialogTitle>
                                <DialogDescription>Apps use API keys to send email from any address at {domain.name}, through the REST API or SMTP.</DialogDescription>
                            </DialogHeader>
                            <FormInput formik={formik} name="name" label="Name" placeholder="Website contact form" autoComplete="off" autoFocus />
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={() => close(false)}>Cancel</Button>
                                <Button type="submit" disabled={formik.isSubmitting}>
                                    {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                                    Create API Key
                                </Button>
                            </DialogFooter>
                        </form>
                }
            </DialogContent>
        </Dialog>
    );
}