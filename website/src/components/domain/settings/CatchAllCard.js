'use client';

import { InboxIcon } from 'lucide-react';
import { toast } from 'sonner';
import IconCard from '@/components/IconCard';
import { Field, FieldDescription, FieldLabel } from '@/components/shadcn/field';
import { Select, SelectContent, SelectItem, SelectSeparator, SelectTrigger, SelectValue } from '@/components/shadcn/select';
import useDomain from '@/hooks/useDomain';
import requestAPI from '@/util/requestAPI';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

// CatchAllCard picks the mailbox that gets email sent to addresses of the domain that have no mailbox
export default function CatchAllCard() {
    const { id, data: domain } = useDomain();
    const queryClient = useQueryClient();
    const mailboxes = useQuery({ queryKey: ['mail', 'mailboxes'], throwOnError: true });

    const update = useMutation({
        mutationFn: (mailboxID) => requestAPI(`/api/domains/${id}`, { method: 'PATCH', body: { catch_all_mailbox_id: mailboxID } }),
        onSuccess: (result) => {
            queryClient.setQueryData(['domains', id], result);
            toast.success(result.catch_all_mailbox_id ? 'Unknown addresses now go to the chosen mailbox' : 'Email to unknown addresses is now rejected');
        },
        onError: (error) => toast.error(error.message)
    });

    const own = (mailboxes.data ?? []).filter((mailbox) => mailbox.domain_id === id);
    const others = (mailboxes.data ?? []).filter((mailbox) => mailbox.domain_id !== id);

    return (
        <IconCard title="Catch-all mailbox" description="Where email to addresses without a mailbox goes" icon={InboxIcon}>
            <Field>
                <FieldLabel>Send unknown addresses to</FieldLabel>
                <Select
                    value={domain.catch_all_mailbox_id ?? 'none'}
                    onValueChange={(value) => update.mutate(value === 'none' ? null : value)}
                    disabled={!mailboxes.data || update.isPending}
                >
                    <SelectTrigger className="w-full md:w-96">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectItem value="none">Nobody (reject the email)</SelectItem>
                        {own.length > 0 ? <SelectSeparator /> : null}
                        {own.map((mailbox) => <SelectItem key={mailbox.id} value={mailbox.id}>{mailbox.address}</SelectItem>)}
                        {others.length > 0 ? <SelectSeparator /> : null}
                        {others.map((mailbox) => <SelectItem key={mailbox.id} value={mailbox.id}>{mailbox.address}</SelectItem>)}
                    </SelectContent>
                </Select>
                <FieldDescription>
                    With a catch-all mailbox, email to anything@{domain.name} is delivered even when there is no such mailbox. It also attracts more spam,
                    so only turn it on if you need it.
                </FieldDescription>
            </Field>
        </IconCard>
    );
}