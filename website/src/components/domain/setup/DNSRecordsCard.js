'use client';

import { InfoIcon, ListChecksIcon, Loader2Icon, RefreshCwIcon } from 'lucide-react';
import { toast } from 'sonner';
import CopyButton from '@/components/CopyButton';
import IconCard from '@/components/IconCard';
import StatusBadge from '@/components/StatusBadge';
import TableContainer from '@/components/TableContainer';
import Timestamp from '@/components/Timestamp';
import { Alert, AlertDescription } from '@/components/shadcn/alert';
import { Button } from '@/components/shadcn/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useDomain from '@/hooks/useDomain';
import requestAPI from '@/util/requestAPI';
import { useMutation, useQueryClient } from '@tanstack/react-query';

const resultStatuses = {
    pass: { label: 'Found', tone: 'success' },
    fail: { label: 'Wrong value', tone: 'danger' },
    missing: { label: 'Not found', tone: 'warning' }
};

// hostName is a record's name as most DNS providers ask for it: relative to the domain, with @ for the domain itself
function hostName(name, domain) {
    if (name === domain) return '@';
    if (name.endsWith(`.${domain}`)) return name.slice(0, -(domain.length + 1));

    return name;
}

export default function DNSRecordsCard() {
    const { id, data: domain } = useDomain();
    const queryClient = useQueryClient();

    const verify = useMutation({
        mutationFn: () => requestAPI(`/api/domains/${id}/verify`, { method: 'POST' }),
        onSuccess: (result) => {
            queryClient.setQueryData(['domains', id], result);
            queryClient.invalidateQueries({ queryKey: ['domains'], exact: true });
            queryClient.invalidateQueries({ queryKey: ['overview'] });

            if (result.verified_at && !domain.verified_at) toast.success(`${result.name} is verified`);
        },
        onError: (error) => toast.error(error.message)
    });

    const results = Object.fromEntries((domain.dns_check?.records ?? []).map((result) => [result.id, result]));

    return (
        <IconCard
            title="DNS records"
            description={domain.dns_check ? <>Last checked <Timestamp date={domain.dns_check.checked_at} /></> : 'Not checked yet'}
            icon={ListChecksIcon}
            actions={
                <Button onClick={() => verify.mutate()} disabled={verify.isPending} className="w-full md:w-auto">
                    {verify.isPending ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : <RefreshCwIcon data-icon="inline-start" />}
                    Check Records
                </Button>
            }
        >
            {
                !domain.verified_at
                    ? <Alert>
                        <InfoIcon />
                        <AlertDescription>
                            Sign in to the company you bought {domain.name} from (or wherever its DNS is hosted) and add each record below. Mailstead checks
                            them every few minutes, so you can leave this page; changes usually show up within minutes but can take up to a few hours.
                        </AlertDescription>
                    </Alert>
                    : null
            }
            <TableContainer>
                <Table>
                    <TableHeader className="bg-muted/50">
                        <TableRow>
                            <TableHead className="w-20">Type</TableHead>
                            <TableHead>Name</TableHead>
                            <TableHead>Value</TableHead>
                            <TableHead className="w-32 text-right">Status</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {
                            domain.records.map((record) => {
                                const result = results[record.id];
                                const status = result ? resultStatuses[result.status] : { label: 'Not checked', tone: 'neutral' };

                                return (
                                    <TableRow key={record.id} className="hover:bg-transparent">
                                        <TableCell className="align-top">
                                            <div className="font-mono text-xs font-semibold">{record.type}</div>
                                            <div className="mt-1 text-xs text-muted-foreground">{record.required ? 'Required' : 'Recommended'}</div>
                                        </TableCell>
                                        <TableCell className="align-top">
                                            <div className="flex items-center gap-1">
                                                <span className="font-mono text-xs">{hostName(record.name, domain.name)}</span>
                                                <CopyButton value={hostName(record.name, domain.name)} label="Copy name" />
                                            </div>
                                            <div className="max-w-56 truncate text-xs text-muted-foreground" title={record.name}>{record.name}</div>
                                        </TableCell>
                                        <TableCell className="max-w-md align-top whitespace-normal">
                                            <div className="flex items-start gap-1">
                                                <span className="min-w-0 flex-1 font-mono text-xs break-all">{record.value}</span>
                                                <CopyButton value={record.value} label="Copy value" />
                                            </div>
                                            {
                                                record.priority
                                                    ? <div className="text-xs text-muted-foreground">Priority: <span className="font-mono">{record.priority}</span></div>
                                                    : null
                                            }
                                            <div className="mt-1 text-xs text-muted-foreground">{record.purpose}</div>
                                            {
                                                result && result.status !== 'pass' && result.message
                                                    ? <div className="mt-2 rounded-md bg-muted px-2.5 py-2 text-xs">
                                                        <div>{result.message}</div>
                                                        {
                                                            result.found.length > 0
                                                                ? <div className="mt-1 font-mono break-all text-muted-foreground">Found: {result.found.join(', ')}</div>
                                                                : null
                                                        }
                                                    </div>
                                                    : null
                                            }
                                        </TableCell>
                                        <TableCell className="text-right align-top">
                                            <StatusBadge tone={status.tone}>{status.label}</StatusBadge>
                                        </TableCell>
                                    </TableRow>
                                );
                            })
                        }
                    </TableBody>
                </Table>
            </TableContainer>
            <p className="text-xs text-muted-foreground">
                Some DNS providers want the full name instead of the short one, or add the domain to the end themselves. If a record is not found
                after a while, check that the name did not end up as {domain.name}.{domain.name}. The DKIM value is long; paste it in full.
            </p>
        </IconCard>
    );
}