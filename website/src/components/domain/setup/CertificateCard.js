'use client';

import { format } from 'date-fns';
import { Loader2Icon, RefreshCwIcon, ShieldCheckIcon } from 'lucide-react';
import { toast } from 'sonner';
import IconCard from '@/components/IconCard';
import StatusBadge from '@/components/StatusBadge';
import { Alert, AlertDescription, AlertTitle } from '@/components/shadcn/alert';
import { Button } from '@/components/shadcn/button';
import useDomain from '@/hooks/useDomain';
import requestAPI from '@/util/requestAPI';
import { useMutation, useQueryClient } from '@tanstack/react-query';

const statuses = {
    none: { label: 'Not requested', tone: 'neutral' },
    pending: { label: 'Requesting', tone: 'info' },
    issued: { label: 'Active', tone: 'success' },
    failed: { label: 'Failed', tone: 'danger' }
};

export default function CertificateCard() {
    const { id, data: domain } = useDomain();
    const queryClient = useQueryClient();
    const certificate = domain.certificate;

    const request = useMutation({
        mutationFn: () => requestAPI(`/api/domains/${id}/certificate`, { method: 'POST' }),
        onSuccess: (result) => queryClient.setQueryData(['domains', id], result),
        onError: (error) => toast.error(error.message)
    });

    const status = statuses[certificate.status] ?? statuses.none;

    return (
        <IconCard
            title="TLS certificate"
            description={`Encrypts connections to ${domain.mail_host}`}
            icon={ShieldCheckIcon}
            actions={
                <>
                    <StatusBadge tone={status.tone}>{status.label}</StatusBadge>
                    {
                        domain.verified_at && (certificate.status === 'failed' || certificate.status === 'none')
                            ? <Button variant="outline" size="sm" onClick={() => request.mutate()} disabled={request.isPending}>
                                {request.isPending ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : <RefreshCwIcon data-icon="inline-start" />}
                                {certificate.status === 'failed' ? 'Try Again' : 'Request Certificate'}
                            </Button>
                            : null
                    }
                </>
            }
        >
            {certificate.status === 'issued' ? <p className="text-sm text-muted-foreground">Issued by Let&apos;s Encrypt and renewed automatically. It expires on {format(certificate.expires_at, 'PPP')}, but is renewed well before then.</p> : null}
            {certificate.status === 'pending' ? <p className="text-sm text-muted-foreground">Let&apos;s Encrypt is checking that {domain.mail_host} points to this server. This usually takes under a minute.</p> : null}
            {certificate.status === 'none' && !domain.verified_at ? <p className="text-sm text-muted-foreground">Requested automatically once the DNS records above are found.</p> : null}
            {
                certificate.status === 'failed'
                    ? <Alert variant="destructive" className="border-destructive/40 bg-destructive/5">
                        <AlertTitle>Let&apos;s Encrypt could not issue the certificate</AlertTitle>
                        <AlertDescription>
                            <p className="break-words">{certificate.error}</p>
                            <p className="mt-1">Make sure port 80 on this server can be reached from the internet, then try again. Until then, email apps see a self-signed certificate.</p>
                        </AlertDescription>
                    </Alert>
                    : null
            }
        </IconCard>
    );
}