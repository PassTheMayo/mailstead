'use client';

import { useFormik } from 'formik';
import { Loader2Icon } from 'lucide-react';
import { toast } from 'sonner';
import * as yup from 'yup';
import FormInput from '@/components/FormInput';
import FormTextarea from '@/components/FormTextarea';
import SegmentedControl from '@/components/SegmentedControl';
import folderMeta from '@/components/mail/folderMeta';
import { Button } from '@/components/shadcn/button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/shadcn/dialog';
import { Field, FieldContent, FieldDescription, FieldError, FieldLabel, FieldLegend, FieldSet } from '@/components/shadcn/field';
import { Select, SelectContent, SelectItem, SelectSeparator, SelectTrigger, SelectValue } from '@/components/shadcn/select';
import { Switch } from '@/components/shadcn/switch';
import domainListSchema from '@/util/domainListSchema';
import ipListSchema from '@/util/ipListSchema';
import requestAPI from '@/util/requestAPI';
import splitAddresses from '@/util/splitAddresses';
import splitLines from '@/util/splitLines';
import { useQueryClient } from '@tanstack/react-query';

// textListSchema validates text to look for in an email's subject or body, written one piece per line
const textListSchema = yup.string().test('text', 'Enter the text to look for', (value, context) => {
    const lines = splitLines(value);

    if (lines.some((line) => line.length > 200)) return context.createError({ message: 'Each line can be at most 200 characters long' });
    if (lines.length > 50) return context.createError({ message: 'Use at most 50 lines' });

    return true;
});

const schema = yup.object({
    name: yup.string().trim().max(50, 'Use at most 50 characters').required('Give the filter a name'),
    domains: domainListSchema,
    not_domains: domainListSchema,
    ips: ipListSchema,
    not_ips: ipListSchema,
    subject: textListSchema,
    not_subject: textListSchema,
    content: textListSchema,
    not_content: textListSchema,
    reject: yup.boolean(),
    folder_id: yup.string(),
    mark_read: yup.boolean(),
    stop: yup.boolean()
}).noUnknown('Cannot contain any unknown keys').required('Required');

const outcomes = [
    { value: 'deliver', text: 'Deliver it' },
    { value: 'reject', text: 'Reject it' }
];

const missingFolderMessage = 'The folder this filter moved email to was deleted. Choose another one.';

// conditionFields are the fields of each kind of condition: what an email has to match one line of, and what it has to
// match none of
const conditionFields = ['domains', 'not_domains', 'ips', 'not_ips', 'subject', 'not_subject', 'content', 'not_content'];

// validate checks what the schema cannot: that the filter looks for something, does something with what it finds, and
// moves email to one of the mailbox's folders that still exists
function validate(values, folders) {
    const errors = {};

    if (conditionFields.every((field) => values[field].trim().length < 1)) {
        errors.conditions = 'Fill in at least one condition';
    }

    if (!values.reject && !values.folder_id && !values.mark_read && !values.stop) {
        errors.actions = 'Choose at least one thing for the filter to do';
    }

    if (!values.reject && values.folder_id && !folders.some((folder) => folder.id === values.folder_id)) {
        errors.folder_id = missingFolderMessage;
    }

    return errors;
}

// FilterDialog creates a filter for a mailbox, or edits filter when given one. Folders are the mailbox's, to choose the
// one the filter moves email to.
export default function FilterDialog({
    mailbox,
    folders,
    filter = null,
    open,
    onOpenChange
}) {
    const queryClient = useQueryClient();

    const formik = useFormik({
        initialValues: {
            name: filter?.name ?? '',
            domains: filter?.conditions.domains.join('\n') ?? '',
            not_domains: filter?.conditions.not_domains.join('\n') ?? '',
            ips: filter?.conditions.ips.join('\n') ?? '',
            not_ips: filter?.conditions.not_ips.join('\n') ?? '',
            subject: filter?.conditions.subject.join('\n') ?? '',
            not_subject: filter?.conditions.not_subject.join('\n') ?? '',
            content: filter?.conditions.content.join('\n') ?? '',
            not_content: filter?.conditions.not_content.join('\n') ?? '',
            reject: filter?.actions.reject ?? false,
            folder_id: filter?.actions.folder_id ?? '',
            mark_read: filter?.actions.mark_read ?? false,
            stop: filter?.actions.stop ?? false
        },
        enableReinitialize: true,
        validationSchema: schema,
        validate: (values) => validate(values, folders),
        onSubmit: async (values, { resetForm }) => {
            const { name, domains, not_domains, ips, not_ips, subject, not_subject, content, not_content, reject, folder_id, mark_read, stop } = schema.cast(values);

            const body = {
                name,
                conditions: {
                    domains: splitAddresses(domains),
                    not_domains: splitAddresses(not_domains),
                    ips: splitAddresses(ips),
                    not_ips: splitAddresses(not_ips),
                    subject: splitLines(subject),
                    not_subject: splitLines(not_subject),
                    content: splitLines(content),
                    not_content: splitLines(not_content)
                },
                actions: { reject, folder_id: folder_id || null, mark_read, stop }
            };

            try {
                if (filter) await requestAPI(`/api/mail/${mailbox.id}/filters/${filter.id}`, { method: 'PATCH', body });
                else await requestAPI(`/api/mail/${mailbox.id}/filters`, { method: 'POST', body });

                await queryClient.invalidateQueries({ queryKey: ['mail', mailbox.id, 'filters'] });

                toast.success(filter ? `The ${name} filter was updated` : `The ${name} filter was created`);
                resetForm();
                onOpenChange(false);
            } catch (error) {
                toast.error(error.message);
            }
        }
    });

    // Field errors show once the form is first submitted rather than as a field loses focus: an error appearing as the
    // pointer goes down on a switch or button further down would move it out from under the click
    const fieldFormik = { ...formik, touched: formik.submitCount > 0 ? formik.touched : {} };

    // A folder deleted since the filter was saved is still shown as chosen, with why the filter needs another
    const folderMissing = Boolean(formik.values.folder_id) && !folders.some((folder) => folder.id === formik.values.folder_id);

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="flex max-h-[90svh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
                <form onSubmit={formik.handleSubmit} className="flex min-h-0 flex-1 flex-col">
                    <DialogHeader className="border-b p-4">
                        <DialogTitle>{filter ? `Edit the ${filter.name} filter` : 'Create a filter'}</DialogTitle>
                        <DialogDescription>It acts on new email to {mailbox?.address} that meets its conditions.</DialogDescription>
                    </DialogHeader>
                    <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto p-4">
                        <FormInput formik={fieldFormik} name="name" label="Name" placeholder="Newsletters" autoComplete="off" autoFocus />
                        <FieldSet>
                            <FieldLegend variant="label">Conditions</FieldLegend>
                            <FieldDescription>
                                An email has to meet every condition you fill in, matching one of its lines, or none of them when it says not. Leave the others empty.
                            </FieldDescription>
                            <div className="flex flex-col gap-5">
                                <div className="grid gap-3 md:grid-cols-2 md:gap-x-5 md:gap-y-2">
                                    <FormTextarea formik={fieldFormik} name="domains" label="Sender domain is" placeholder="example.com" />
                                    <FormTextarea formik={fieldFormik} name="not_domains" label="Sender domain is not" placeholder="news.example.com" />
                                    <FieldDescription className="md:col-span-2">One per line. Their subdomains match too.</FieldDescription>
                                </div>
                                <div className="grid gap-3 md:grid-cols-2 md:gap-x-5 md:gap-y-2">
                                    <FormTextarea formik={fieldFormik} name="ips" label="Source IP is" placeholder="203.0.113.0/24" />
                                    <FormTextarea formik={fieldFormik} name="not_ips" label="Source IP is not" placeholder="203.0.113.7" />
                                    <FieldDescription className="md:col-span-2">The address of the server it comes from. One address or CIDR range per line.</FieldDescription>
                                </div>
                                <div className="grid gap-3 md:grid-cols-2 md:gap-x-5 md:gap-y-2">
                                    <FormTextarea formik={fieldFormik} name="subject" label="Subject contains" placeholder="Invoice" />
                                    <FormTextarea formik={fieldFormik} name="not_subject" label="Subject does not contain" placeholder="Reminder" />
                                    <FieldDescription className="md:col-span-2">One word or phrase per line, in any case.</FieldDescription>
                                </div>
                                <div className="grid gap-3 md:grid-cols-2 md:gap-x-5 md:gap-y-2">
                                    <FormTextarea formik={fieldFormik} name="content" label="Body contains" placeholder="unsubscribe" />
                                    <FormTextarea formik={fieldFormik} name="not_content" label="Body does not contain" placeholder="your order" />
                                    <FieldDescription className="md:col-span-2">One word or phrase per line, in any case.</FieldDescription>
                                </div>
                            </div>
                            {
                                formik.submitCount > 0 && formik.errors.conditions
                                    ? <FieldError>{formik.errors.conditions}</FieldError>
                                    : null
                            }
                        </FieldSet>
                        <FieldSet>
                            <FieldLegend variant="label">Actions</FieldLegend>
                            <SegmentedControl
                                label="What to do with matching email"
                                value={formik.values.reject ? 'reject' : 'deliver'}
                                options={outcomes}
                                onChange={(value) => formik.setFieldValue('reject', value === 'reject')}
                                className="self-start"
                            />
                            {
                                formik.values.reject
                                    ? <FieldDescription>
                                        The email is refused, so its sender is told it was not delivered, and the filters after this one do not run.
                                        When other mailboxes here receive it too and do not reject it, they still get it.
                                    </FieldDescription>
                                    : <>
                                        <Field data-invalid={folderMissing}>
                                            <FieldLabel htmlFor="folder_id">Move to folder</FieldLabel>
                                            <Select value={formik.values.folder_id || 'none'} onValueChange={(value) => formik.setFieldValue('folder_id', value === 'none' ? '' : value)}>
                                                <SelectTrigger id="folder_id" className="w-full" aria-invalid={folderMissing}>
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    <SelectItem value="none">Do not move it</SelectItem>
                                                    {folderMissing ? <SelectItem value={formik.values.folder_id}>A deleted folder</SelectItem> : null}
                                                    <SelectSeparator />
                                                    {
                                                        folders.filter((folder) => folder.name !== 'INBOX').map((folder) => {
                                                            const meta = folderMeta(folder);

                                                            return (
                                                                <SelectItem key={folder.id} value={folder.id}>
                                                                    <meta.icon />
                                                                    {meta.path}
                                                                </SelectItem>
                                                            );
                                                        })
                                                    }
                                                </SelectContent>
                                            </Select>
                                            <FieldDescription>Email that lands in Junk stays there.</FieldDescription>
                                            {
                                                folderMissing
                                                    ? <FieldError>{missingFolderMessage}</FieldError>
                                                    : null
                                            }
                                        </Field>
                                        <Field orientation="horizontal">
                                            <FieldContent>
                                                <FieldLabel htmlFor="mark_read">Mark as read</FieldLabel>
                                                <FieldDescription>It arrives already read.</FieldDescription>
                                            </FieldContent>
                                            <Switch id="mark_read" checked={formik.values.mark_read} onCheckedChange={(checked) => formik.setFieldValue('mark_read', checked)} />
                                        </Field>
                                        <Field orientation="horizontal">
                                            <FieldContent>
                                                <FieldLabel htmlFor="stop">Stop processing more filters</FieldLabel>
                                                <FieldDescription>The filters after this one do not run on email it matches.</FieldDescription>
                                            </FieldContent>
                                            <Switch id="stop" checked={formik.values.stop} onCheckedChange={(checked) => formik.setFieldValue('stop', checked)} />
                                        </Field>
                                    </>
                            }
                            {
                                formik.submitCount > 0 && formik.errors.actions
                                    ? <FieldError>{formik.errors.actions}</FieldError>
                                    : null
                            }
                        </FieldSet>
                    </div>
                    <DialogFooter className="m-0">
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
                        <Button type="submit" disabled={formik.isSubmitting}>
                            {formik.isSubmitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                            {filter ? 'Save Changes' : 'Create Filter'}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}