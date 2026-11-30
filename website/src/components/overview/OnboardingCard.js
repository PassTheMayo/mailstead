'use client';

import { GlobeIcon, InboxIcon, PlusIcon, ShieldCheckIcon } from 'lucide-react';
import { useState } from 'react';
import CreateDomainDialog from '@/components/domains/CreateDomainDialog';
import { Button } from '@/components/shadcn/button';
import { Card, CardContent } from '@/components/shadcn/card';

const steps = [
    { icon: GlobeIcon, title: 'Add your domain', description: 'The domain your email addresses end with, such as example.com.' },
    { icon: ShieldCheckIcon, title: 'Add its DNS records', description: 'Mailstead lists each record, checks them, and gets TLS certificates.' },
    { icon: InboxIcon, title: 'Create mailboxes', description: 'Then read and send email here, or in any email app.' }
];

// OnboardingCard welcomes a new server that has no domains yet and starts adding the first one
export default function OnboardingCard() {
    const [open, setOpen] = useState(false);

    return (
        <Card>
            <CardContent className="flex flex-col gap-5">
                <div>
                    <h2 className="text-xl font-semibold tracking-tight">Let&apos;s set up your first domain</h2>
                    <p className="mt-1 max-w-2xl text-sm text-muted-foreground">Your server is running. Add a domain to start receiving and sending email with it.</p>
                </div>
                <ol className="grid gap-4 md:grid-cols-3">
                    {
                        steps.map((step, index) => (
                            <li key={step.title} className="flex gap-3 rounded-lg border bg-muted/30 p-4">
                                <div className="flex size-8 shrink-0 items-center justify-center rounded-lg border bg-card text-muted-foreground">
                                    <step.icon className="size-4" />
                                </div>
                                <div>
                                    <div className="text-sm font-medium">{index + 1}. {step.title}</div>
                                    <div className="mt-0.5 text-xs text-muted-foreground">{step.description}</div>
                                </div>
                            </li>
                        ))
                    }
                </ol>
                <Button size="lg" className="w-full md:w-auto md:self-start" onClick={() => setOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Add Domain
                </Button>
            </CardContent>
            <CreateDomainDialog open={open} onOpenChange={setOpen} />
        </Card>
    );
}