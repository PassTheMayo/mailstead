'use client';

import { Fragment } from 'react';
import { Badge } from '@/components/shadcn/badge';
import { Select, SelectContent, SelectGroup, SelectItem, SelectLabel, SelectSeparator, SelectTrigger, SelectValue } from '@/components/shadcn/select';
import useMailParams from '@/hooks/useMailParams';
import displayName from '@/util/displayName';

// groupByDomain groups mailboxes by the domain of their address, with the domains and each domain's mailboxes in
// alphabetical order
function groupByDomain(mailboxes) {
    const groups = {};

    for (const mailbox of mailboxes) {
        const domain = mailbox.address.slice(mailbox.address.lastIndexOf('@') + 1);

        (groups[domain] ??= []).push(mailbox);
    }

    return Object.keys(groups).sort().map((domain) => ({
        domain,
        mailboxes: groups[domain].sort((a, b) => displayName(a).localeCompare(displayName(b)))
    }));
}

// MailboxSelect switches between the mailboxes an administrator can read. The list shows each mailbox's name over its
// address and how many unread emails its inbox has, grouped by domain; the trigger shows the chosen mailbox's address.
export default function MailboxSelect({ mailboxes }) {
    const { mailboxID, navigate } = useMailParams();
    const selected = mailboxes.find((mailbox) => mailbox.id === mailboxID);

    return (
        <Select value={mailboxID ?? ''} onValueChange={(value) => navigate({ mailbox: value, folder: null, message: null })}>
            <SelectTrigger className="w-full" aria-label="Mailbox">
                <SelectValue placeholder="Choose a mailbox">{selected?.address}</SelectValue>
            </SelectTrigger>
            <SelectContent>
                {
                    groupByDomain(mailboxes).map((group, index) => (
                        <Fragment key={group.domain}>
                            {index > 0 ? <SelectSeparator /> : null}
                            <SelectGroup>
                                <SelectLabel>{group.domain}</SelectLabel>
                                {
                                    group.mailboxes.map((mailbox) => (
                                        <SelectItem key={mailbox.id} value={mailbox.id} className="*:[span]:last:flex-1">
                                            <div className="flex flex-1 flex-col">
                                                <span>{displayName(mailbox)}</span>
                                                {mailbox.name ? <span className="text-xs text-muted-foreground">{mailbox.address}</span> : null}
                                            </div>
                                            {
                                                mailbox.unread > 0
                                                    ? <Badge className="min-w-5 px-1.5 text-[11px] font-semibold text-primary-foreground!">{mailbox.unread.toLocaleString()}</Badge>
                                                    : null
                                            }
                                        </SelectItem>
                                    ))
                                }
                            </SelectGroup>
                        </Fragment>
                    ))
                }
            </SelectContent>
        </Select>
    );
}