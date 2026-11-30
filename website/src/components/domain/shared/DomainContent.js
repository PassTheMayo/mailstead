'use client';

import { GlobeIcon } from 'lucide-react';
import Link from 'next/link';
import PageTitle from '@/components/PageTitle';
import DomainStatusBadge from '@/components/domain/shared/DomainStatusBadge';
import DomainTabs from '@/components/domain/shared/DomainTabs';
import { Button } from '@/components/shadcn/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Skeleton } from '@/components/shadcn/skeleton';
import useDomain from '@/hooks/useDomain';

// DomainContent shows a domain page's title and tabs, then its content once the domain has loaded
export default function DomainContent({ description, children }) {
    const { data, isPending, error } = useDomain();

    if (error) throw error;

    if (isPending) {
        return (
            <div className="flex flex-col gap-6">
                <Skeleton className="h-12 w-72" />
                <Skeleton className="h-9 w-full" />
                <Skeleton className="h-64 rounded-xl" />
            </div>
        );
    }

    if (!data) {
        return (
            <Empty className="border border-dashed">
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <GlobeIcon />
                    </EmptyMedia>
                    <EmptyTitle>Domain not found</EmptyTitle>
                    <EmptyDescription>This domain does not exist. It may have been deleted.</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                    <Button variant="outline" asChild>
                        <Link href="/domains">Back to domains</Link>
                    </Button>
                </EmptyContent>
            </Empty>
        );
    }

    return (
        <>
            <PageTitle title={data.name} description={description} addons={<DomainStatusBadge domain={data} />} />
            <DomainTabs />
            {children}
        </>
    );
}