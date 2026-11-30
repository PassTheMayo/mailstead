'use client';

import { format } from 'date-fns';
import { Loader2Icon, RefreshCwIcon, ShieldCheckIcon } from 'lucide-react';
import { toast } from 'sonner';
import IconCard from '@/components/IconCard';
import StatusBadge from '@/components/StatusBadge';
import { Button } from '@/components/shadcn/button';
import requestAPI from '@/util/requestAPI';
import { useMutation, useQueryClient } from '@tanstack/react-query';

const statuses = {
    none: { label: 'Not issued', tone: 'neutral' },
    pending: { label: 'Requesting', tone: 'info' },
    issued: { label: 'Active', tone: 'success' },
    failed: { label: 'Failed', tone: 'danger' }
};

export default function HostnameCertificateCard({ settings }) {
    const queryClient = useQueryClient();
    const certificate = settings.certificate;
    const status = statuses[certificate.status] ?? statuses.none;

    const request = useMutation({
        mutationFn: () => requestAPI('/api/settings/certificate', { method: 'POST' }),
        onSuccess: (result) => queryClient.setQueryData(['settings'], result),
        onError: (error) => toast.error(error.message)
    });

    return (
        <IconCard
            title="Hostname certificate"
            description={`The TLS certificate for ${settings.hostname}`}
            icon={ShieldCheckIcon}
            actions={
                <>
                    <StatusBadge tone={status.tone}>{status.label}</StatusBadge>
                    {
                        certificate.status !== 'issued' && certificate.status !== 'pending'
                            ? <Button variant="outline" size="sm" onClick={() => request.mutate()} disabled={request.isPending}>
                                {request.isPending ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : <RefreshCwIcon data-icon="inline-start" />}
                                Request Certificate
                            </Button>
                            : null
                    }
                </>
            }
        >
            <p className="text-sm text-muted-foreground">
                {certificate.status === 'issued' ? `Renewed automatically; the current one expires on ${format(certificate.expires_at, 'PPP')}.` : null}
                {certificate.status === 'pending' ? 'Let\'s Encrypt is checking that the hostname points to this server.' : null}
                {certificate.status === 'failed' ? certificate.error : null}
                {certificate.status === 'none' ? 'Requested automatically once the hostname points to this server. Used for the web interface and by email apps that connect with the hostname.' : null}
            </p>
        </IconCard>
    );
}