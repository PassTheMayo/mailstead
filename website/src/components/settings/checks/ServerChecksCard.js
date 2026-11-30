'use client';

import { CircleCheckIcon, CircleXIcon, Loader2Icon, PlayIcon, StethoscopeIcon, TriangleAlertIcon } from 'lucide-react';
import { useEffect } from 'react';
import IconCard from '@/components/IconCard';
import { Button } from '@/components/shadcn/button';
import { Item, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '@/components/shadcn/item';
import { Skeleton } from '@/components/shadcn/skeleton';
import requestAPI from '@/util/requestAPI';
import { useMutation } from '@tanstack/react-query';

const icons = {
    pass: <CircleCheckIcon className="size-4 text-success" />,
    fail: <CircleXIcon className="size-4 text-destructive" />,
    missing: <TriangleAlertIcon className="size-4 text-warning" />
};

// ServerChecksCard checks what other mail servers look at before trusting this one
export default function ServerChecksCard() {
    const checks = useMutation({ mutationFn: () => requestAPI('/api/settings/checks', { method: 'POST' }) });

    useEffect(() => {
        checks.mutate();
    }, []);

    return (
        <IconCard
            title="Deliverability checks"
            description="What other mail servers check before they accept your email"
            icon={StethoscopeIcon}
            actions={
                <Button variant="outline" size="sm" onClick={() => checks.mutate()} disabled={checks.isPending}>
                    {checks.isPending ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : <PlayIcon data-icon="inline-start" />}
                    Run Checks
                </Button>
            }
        >
            {checks.error ? <p className="text-sm text-destructive">{checks.error.message}</p> : null}
            {
                checks.data
                    ? <div className="flex flex-col gap-2">
                        {
                            checks.data.map((check) => (
                                <Item key={check.id} variant="outline">
                                    <ItemMedia>{icons[check.status]}</ItemMedia>
                                    <ItemContent>
                                        <ItemTitle>{check.label}</ItemTitle>
                                        {check.found ? <ItemDescription className="font-mono text-xs">Found: {check.found}</ItemDescription> : null}
                                        {check.message ? <ItemDescription>{check.message}</ItemDescription> : null}
                                    </ItemContent>
                                </Item>
                            ))
                        }
                    </div>
                    : checks.isPending
                        ? <div className="flex flex-col gap-2">
                            {[0, 1, 2].map((index) => <Skeleton key={index} className="h-14" />)}
                        </div>
                        : null
            }
        </IconCard>
    );
}