'use client';

import ActivityChart from '@/components/ActivityChart';
import RecentActivity from '@/components/RecentActivity';
import AttentionList from '@/components/overview/AttentionList';
import OnboardingCard from '@/components/overview/OnboardingCard';
import StatTiles from '@/components/overview/StatTiles';
import { Skeleton } from '@/components/shadcn/skeleton';
import { useQuery } from '@tanstack/react-query';

export default function Overview() {
    const overview = useQuery({ queryKey: ['overview'], refetchInterval: 30000, throwOnError: true });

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

    const { counts, stats, attention, events } = overview.data;

    return (
        <div className="flex flex-col gap-6">
            {counts.domains === 0 ? <OnboardingCard /> : null}
            <StatTiles counts={counts} />
            <ActivityChart stats={stats} />
            <div className="grid gap-6 lg:grid-cols-2">
                <AttentionList items={attention} />
                <RecentActivity events={events} />
            </div>
        </div>
    );
}