'use client';

import { cn } from 'cn';
import { CheckIcon, Loader2Icon, XIcon } from 'lucide-react';
import Link from 'next/link';
import { Card, CardContent } from '@/components/shadcn/card';
import useDomain from '@/hooks/useDomain';

// SetupProgress shows how far a domain is through being set up: DNS records, TLS certificate, mailboxes
export default function SetupProgress() {
    const { id, data: domain } = useDomain();

    const required = domain.records.filter((record) => record.required);
    const found = required.filter((record) => domain.dns_check?.records.some((result) => result.id === record.id && result.status === 'pass'));

    const steps = [
        {
            title: 'DNS records',
            state: domain.verified_at ? 'done' : 'current',
            detail: domain.verified_at ? 'All required records found' : `${found.length} of ${required.length} required records found`
        },
        {
            title: 'TLS certificate',
            state: { issued: 'done', pending: 'working', failed: 'failed' }[domain.certificate.status] ?? (domain.verified_at ? 'current' : 'waiting'),
            detail: {
                issued: 'Secured with Let\'s Encrypt',
                pending: 'Requesting from Let\'s Encrypt',
                failed: 'Could not be issued'
            }[domain.certificate.status] ?? 'Issued once the DNS records are found'
        },
        {
            title: 'Mailboxes',
            state: domain.mailbox_count > 0 ? 'done' : domain.verified_at ? 'current' : 'waiting',
            detail: domain.mailbox_count > 0 ? `${domain.mailbox_count} created` : 'Create the addresses you want',
            href: `/domain/mailboxes?id=${id}`
        }
    ];

    return (
        <Card>
            <CardContent className="grid gap-4 md:grid-cols-3">
                {
                    steps.map((step, index) => {
                        const content = (
                            <div className="flex items-center gap-3">
                                <div
                                    className={cn(
                                        'flex size-8 shrink-0 items-center justify-center rounded-full border text-sm font-semibold',
                                        step.state === 'done' ? 'border-success bg-success text-white' : '',
                                        step.state === 'current' ? 'border-primary text-primary' : '',
                                        step.state === 'working' ? 'border-primary text-primary' : '',
                                        step.state === 'failed' ? 'border-destructive bg-destructive text-white' : '',
                                        step.state === 'waiting' ? 'text-muted-foreground' : ''
                                    )}
                                >
                                    {step.state === 'done' ? <CheckIcon className="size-4" /> : null}
                                    {step.state === 'failed' ? <XIcon className="size-4" /> : null}
                                    {step.state === 'working' ? <Loader2Icon className="size-4 animate-spin" /> : null}
                                    {step.state === 'current' || step.state === 'waiting' ? index + 1 : null}
                                </div>
                                <div className="min-w-0">
                                    <div className={cn('text-sm font-medium', step.state === 'waiting' ? 'text-muted-foreground' : '')}>{step.title}</div>
                                    <div className="truncate text-xs text-muted-foreground">{step.detail}</div>
                                </div>
                            </div>
                        );

                        return step.href
                            ? <Link key={step.title} href={step.href} className="rounded-lg p-1 transition-colors hover:bg-muted/60">{content}</Link>
                            : <div key={step.title} className="p-1">{content}</div>;
                    })
                }
            </CardContent>
        </Card>
    );
}