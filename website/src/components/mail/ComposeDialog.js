'use client';

import { useFormik } from 'formik';
import { Loader2Icon, PaperclipIcon, SendIcon, XIcon } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { toast } from 'sonner';
import * as yup from 'yup';
import composeDraft from '@/components/mail/composeDraft';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import { Input } from '@/components/shadcn/input';
import { Textarea } from '@/components/shadcn/textarea';
import useConfirm from '@/hooks/useConfirm';
import formatBytes from '@/util/formatBytes';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

const titles = { new: 'New email', reply: 'Reply', replyAll: 'Reply to all', forward: 'Forward' };

const schema = yup.object({
    to: yup.string().trim().test('recipients', 'Add at least one recipient', function (value) {
        return Boolean(value || this.parent.cc?.trim() || this.parent.bcc?.trim());
    }),
    cc: yup.string().trim(),
    bcc: yup.string().trim(),
    subject: yup.string().trim().max(998, 'The subject is too long'),
    text: yup.string(),
    in_reply_to: yup.string(),
    references: yup.string(),
    answered_id: yup.string()
}).noUnknown('Cannot contain any unknown keys').required('Required');

// AddressRow is one line of the compose form's header, such as To or Subject
function AddressRow({ label, name, formik, children = null, ...props }) {
    return (
        <div className="flex items-center gap-2 border-b px-4">
            <label htmlFor={name} className="w-14 shrink-0 text-sm text-muted-foreground">{label}</label>
            <Input
                id={name}
                name={name}
                value={formik.values[name]}
                onChange={formik.handleChange}
                className="h-10 border-0 bg-transparent px-0 shadow-none focus-visible:ring-0 dark:bg-transparent"
                autoComplete="off"
                {...props}
            />
            {children}
        </div>
    );
}

// ComposeDialog writes and sends an email from a mailbox: a new one, a reply or a forward of the email in draft
export default function ComposeDialog({ mailbox, draft, onClose }) {
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const fileInput = useRef(null);
    const [files, setFiles] = useState([]);
    const [showCopies, setShowCopies] = useState(false);
    const mode = draft?.mode ?? 'new';

    const formik = useFormik({
        initialValues: composeDraft(mode, draft?.message, mailbox?.address ?? ''),
        enableReinitialize: true,
        validationSchema: schema,
        onSubmit: async (values) => {
            const form = new FormData();

            for (const [key, value] of Object.entries(values)) form.append(key, value);
            for (const file of files) form.append('attachments', file, file.name);

            try {
                await requestAPI(`/api/mail/${mailbox.id}/send`, { method: 'POST', body: form });
                await Promise.all([
                    queryClient.invalidateQueries({ queryKey: ['mail', mailbox.id] }),
                    queryClient.invalidateQueries({ queryKey: ['mail', 'mailboxes'] })
                ]);

                toast.success('Your email was sent');
                onClose();
            } catch (error) {
                toast.error(error.message);
            }
        }
    });

    useEffect(() => {
        setFiles([]);
        setShowCopies(Boolean(formik.initialValues.cc));

        if (mode !== 'forward' || !draft?.message) return;

        // A forward includes the original attachments
        const controller = new AbortController();

        Promise.all(draft.message.attachments.map(async (attachment) => {
            const response = await fetch(`/api/mail/${mailbox.id}/messages/${draft.message.message.id}/attachments/${attachment.index}`, { signal: controller.signal });
            const blob = await response.blob();

            return new File([blob], attachment.filename, { type: attachment.content_type });
        })).then(setFiles).catch(() => {});

        return () => controller.abort();
    }, [draft]);

    const close = async () => {
        if (formik.dirty || (files.length > 0 && mode !== 'forward')) {
            const confirmed = await confirm({ title: 'Discard this email?', description: 'What you wrote is not saved.', confirmLabel: 'Discard', destructive: true });

            if (!confirmed) return;
        }

        onClose();
    };

    const totalSize = files.reduce((total, file) => total + file.size, 0);

    return (
        <Dialog open={draft !== null} onOpenChange={(open) => !open && close()}>
            <DialogContent className="flex max-h-[90svh] flex-col gap-0 overflow-hidden p-0 sm:max-w-3xl">
                <DialogHeader className="border-b px-4 py-3">
                    <DialogTitle>{titles[mode]}</DialogTitle>
                    <DialogDescription className="text-xs">From {mailbox?.name ? `${mailbox.name} <${mailbox.address}>` : mailbox?.address}</DialogDescription>
                </DialogHeader>
                <form onSubmit={formik.handleSubmit} className="flex min-h-0 flex-1 flex-col">
                    <AddressRow label="To" name="to" formik={formik} placeholder="name@example.com, another@example.com" autoFocus={mode !== 'reply' && mode !== 'replyAll'}>
                        {
                            !showCopies
                                ? <Button type="button" variant="ghost" size="sm" className="text-muted-foreground" onClick={() => setShowCopies(true)}>Cc/Bcc</Button>
                                : null
                        }
                    </AddressRow>
                    {
                        showCopies
                            ? <>
                                <AddressRow label="Cc" name="cc" formik={formik} />
                                <AddressRow label="Bcc" name="bcc" formik={formik} />
                            </>
                            : null
                    }
                    <AddressRow label="Subject" name="subject" formik={formik} />
                    {
                        formik.submitCount > 0 && formik.errors.to
                            ? <div className="border-b bg-destructive/5 px-4 py-2 text-xs text-destructive">{formik.errors.to}</div>
                            : null
                    }
                    <Textarea
                        name="text"
                        value={formik.values.text}
                        onChange={formik.handleChange}
                        placeholder="Write your message"
                        autoFocus={mode === 'reply' || mode === 'replyAll'}
                        onFocus={(event) => mode !== 'new' && event.target.setSelectionRange(0, 0)}
                        className="min-h-72 flex-1 resize-none rounded-none border-0 px-4 py-3 shadow-none focus-visible:ring-0 dark:bg-transparent"
                    />
                    {
                        files.length > 0
                            ? <div className="flex flex-wrap gap-2 border-t px-4 py-3">
                                {
                                    files.map((file, index) => (
                                        <span key={`${file.name}-${index}`} className="flex max-w-full items-center gap-1.5 rounded-md border bg-muted/50 py-1 pr-1 pl-2 text-xs">
                                            <PaperclipIcon className="size-3.5 shrink-0 text-muted-foreground" />
                                            <span className="truncate">{file.name}</span>
                                            <span className="shrink-0 text-muted-foreground">{formatBytes(file.size)}</span>
                                            <Button type="button" variant="ghost" size="icon-xs" onClick={() => setFiles(files.filter((_, item) => item !== index))} aria-label={`Remove ${file.name}`}>
                                                <XIcon />
                                            </Button>
                                        </span>
                                    ))
                                }
                            </div>
                            : null
                    }
                    <div className="flex items-center gap-2 border-t px-4 py-3">
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : <SendIcon data-icon="inline-start" />}
                            Send
                        </Button>
                        <Button type="button" variant="ghost" onClick={() => fileInput.current?.click()}>
                            <PaperclipIcon data-icon="inline-start" />
                            Attach
                        </Button>
                        {files.length > 0 ? <span className="text-xs text-muted-foreground">{formatBytes(totalSize)} attached</span> : null}
                        <input
                            ref={fileInput}
                            type="file"
                            multiple
                            hidden
                            onChange={(event) => {
                                setFiles([...files, ...event.target.files]);
                                event.target.value = '';
                            }}
                        />
                    </div>
                </form>
            </DialogContent>
        </Dialog>
    );
}