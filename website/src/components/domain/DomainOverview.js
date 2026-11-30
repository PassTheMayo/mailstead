'use client';

import { ArrowRightIcon, TriangleAlertIcon } from 'lucide-react';
import Link from 'next/link';
import ActivityChart from '@/components/ActivityChart';
import RecentActivity from '@/components/RecentActivity';
import DomainStatTiles from '@/components/domain/DomainStatTiles';
import { Button } from '@/components/shadcn/button';
import { Skeleton } from '@/components/shadcn/skeleton';
import useDomain from '@/hooks/useDomain';
import isDomainSetUp from '@/util/isDomainSetUp';
import { useQuery } from '@tanstack/react-query';

// nextSetupStep is what a domain that is not set up still needs
function nextSetupStep(domain) {
    if (!domain.verified_at) return 'Add its DNS records so it can receive and send email.';
    if (domain.certificate.status !== 'issued') return 'Its TLS certificate has not been issued yet.';

    return 'Create a mailbox to start using it.';
}

// DomainOverview shows how a domain's email is doing, with a reminder to finish its setup until it is done
export default function DomainOverview() {
    const { id, data: domain } = useDomain();
    const overview = useQuery({ queryKey: ['domains', id, 'overview'], refetchInterval: 30000, throwOnError: true });

    if (!overview.data) {
        return (
            <div className="flex flex-col gap-6">
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    {[0, 1, 2, 3].map((index) => <Skeleton key={index} className="h-28 rounded-xl" />)}
                </div>
                <Skeleton className="h-80 rounded-xl" />
            </div>
        );
    }

    return (
        <div className="flex flex-col gap-6">
            {
                !isDomainSetUp(domain)
                    ? <div className="flex flex-col gap-3 rounded-xl border border-warning/40 bg-warning/10 p-4 md:flex-row md:items-center md:justify-between">
                        <div className="flex items-start gap-3">
                            <TriangleAlertIcon className="mt-0.5 size-4 shrink-0 text-warning" />
                            <div>
                                <div className="text-sm font-medium">This domain is not fully set up yet</div>
                                <div className="text-sm text-muted-foreground">{nextSetupStep(domain)}</div>
                            </div>
                        </div>
                        <Button size="sm" className="w-full md:w-auto" asChild>
                            <Link href={`/domain/setup?id=${id}`}>
                                Continue Setup
                                <ArrowRightIcon data-icon="inline-end" />
                            </Link>
                        </Button>
                    </div>
                    : null
            }
            <DomainStatTiles domain={domain} overview={overview.data} />
            <ActivityChart stats={overview.data.stats} />
            <RecentActivity events={overview.data.events} />
        </div>
    );
}