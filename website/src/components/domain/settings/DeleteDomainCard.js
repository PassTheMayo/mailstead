'use client';

import { Trash2Icon } from 'lucide-react';
import { useRouter } from 'next/navigation';
import { toast } from 'sonner';
import IconCard from '@/components/IconCard';
import { Button } from '@/components/shadcn/button';
import useConfirm from '@/hooks/useConfirm';
import useDomain from '@/hooks/useDomain';
import pluralize from '@/util/pluralize';
import requestAPI from '@/util/requestAPI';
import { useQueryClient } from '@tanstack/react-query';

export default function DeleteDomainCard() {
    const router = useRouter();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const { id, data: domain } = useDomain();

    const remove = async () => {
        const confirmed = await confirm({
            title: `Delete ${domain.name}?`,
            description: `Its ${pluralize(domain.mailbox_count, 'mailbox', 'mailboxes')} and all their email, its API keys and its DKIM key are deleted for good.`,
            confirmationText: domain.name,
            confirmLabel: 'Delete Domain',
            destructive: true
        });

        if (!confirmed) return;

        try {
            await requestAPI(`/api/domains/${id}`, { method: 'DELETE' });

            queryClient.removeQueries({ queryKey: ['domains', id] });
            await Promise.all([
                queryClient.invalidateQueries({ queryKey: ['domains'] }),
                queryClient.invalidateQueries({ queryKey: ['mail', 'mailboxes'] }),
                queryClient.invalidateQueries({ queryKey: ['overview'] })
            ]);

            toast.success(`${domain.name} was deleted`);
            router.replace('/domains');
        } catch (error) {
            toast.error(error.message);
        }
    };

    return (
        <IconCard
            title="Delete this domain"
            description="Removes the domain, its mailboxes and all their email from this server"
            icon={Trash2Icon}
            iconClassName="bg-destructive/10 text-destructive"
            className="ring-destructive/30"
            actions={
                <Button variant="destructive" className="w-full md:w-auto" onClick={remove}>
                    <Trash2Icon data-icon="inline-start" />
                    Delete Domain
                </Button>
            }
        />
    );
}