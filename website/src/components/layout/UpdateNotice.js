'use client';

import { ArrowUpCircleIcon, Loader2Icon } from 'lucide-react';
import { useEffect, useState } from 'react';
import { toast } from 'sonner';
import { Button } from '@/components/shadcn/button';
import useConfirm from '@/hooks/useConfirm';
import requestAPI from '@/util/requestAPI';
import { useQuery, useQueryClient } from '@tanstack/react-query';

const ACTIVE_STATES = ['requested', 'running'];

// UpdateNotice tells administrators about a new version of Mailstead, and installs it on servers set up with the install
// script. The website is part of the server, so the page reloads once the server answers as the new version.
export default function UpdateNotice() {
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [upgradingFrom, setUpgradingFrom] = useState(null);

    const updates = useQuery({
        queryKey: ['updates'],
        throwOnError: false,
        refetchInterval: (query) => upgradingFrom !== null || ACTIVE_STATES.includes(query.state.data?.upgrade.state) ? 3000 : 10 * 60 * 1000
    });

    useEffect(() => {
        if (!updates.data) return;

        const { current, upgrade } = updates.data;

        if (upgradingFrom === null && ACTIVE_STATES.includes(upgrade.state)) {
            setUpgradingFrom(current);
        } else if (upgradingFrom !== null && current !== upgradingFrom) {
            window.location.reload();
        } else if (upgradingFrom !== null && upgrade.state === 'failed') {
            setUpgradingFrom(null);
        }
    }, [updates.data, upgradingFrom]);

    if (!updates.data?.latest) return null;

    const { current, latest, release_url: releaseURL, can_upgrade: canUpgrade, upgrade } = updates.data;
    const busy = upgradingFrom !== null || ACTIVE_STATES.includes(upgrade.state);

    const start = async () => {
        const confirmed = await confirm({
            title: `Upgrade to Mailstead ${latest}?`,
            description: 'Mailstead downloads the new version, checks it and restarts with it. Email services pause for a few seconds while it restarts, and nothing is lost. Back up the database first.',
            confirmLabel: 'Upgrade'
        });

        if (!confirmed) return;

        try {
            const result = await requestAPI('/api/updates/upgrade', { method: 'POST' });

            queryClient.setQueryData(['updates'], result);
            setUpgradingFrom(result.current);
        } catch (error) {
            toast.error(error.message);
        }
    };

    return (
        <div className="flex flex-col gap-3 rounded-lg bg-card p-3 text-sm shadow-card ring-1 ring-sidebar-border group-data-[collapsible=icon]:hidden">
            <div className="flex items-start gap-2">
                <ArrowUpCircleIcon className="mt-0.5 size-4 shrink-0 text-primary" />
                <div className="min-w-0 flex-1">
                    <div className="font-medium">Mailstead {latest} is available</div>
                    <div className="text-xs text-muted-foreground">
                        You have {current}. <a href={releaseURL} target="_blank" rel="noreferrer" className="underline-offset-2 hover:underline">What&apos;s new</a>
                    </div>
                </div>
            </div>
            {upgrade.state === 'failed' && !busy ? <div className="text-xs text-destructive">{upgrade.error}</div> : null}
            {
                canUpgrade
                    ? <Button size="sm" className="w-full" disabled={busy} onClick={start}>
                        {busy ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                        {busy ? `Upgrading to ${latest}…` : upgrade.state === 'failed' ? 'Try Again' : 'Upgrade'}
                    </Button>
                    : <div className="text-xs text-muted-foreground">Run the install script again to upgrade.</div>
            }
        </div>
    );
}