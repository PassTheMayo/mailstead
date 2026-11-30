'use client';

import { RadioTowerIcon } from 'lucide-react';
import IconCard from '@/components/IconCard';
import StatusBadge from '@/components/StatusBadge';
import TableContainer from '@/components/TableContainer';
import { Skeleton } from '@/components/shadcn/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useSettings from '@/hooks/useSettings';

const descriptions = {
    https: 'Web interface over HTTPS',
    smtp: 'Receiving email from other servers',
    submission: 'Sending from email apps (STARTTLS)',
    submissions: 'Sending from email apps (SSL/TLS)',
    imap: 'Reading email in apps (STARTTLS)',
    imaps: 'Reading email in apps (SSL/TLS)',
    pop3: 'Downloading email (STARTTLS)',
    pop3s: 'Downloading email (SSL/TLS)'
};

export default function ServicesCard() {
    const settings = useSettings();

    if (!settings.data) return <Skeleton className="h-64 rounded-xl" />;

    return (
        <IconCard title="Services" description={`Ports set in ${settings.data.data_dir}/config.yml; restart Mailstead after changing them`} icon={RadioTowerIcon}>
            <TableContainer>
                <Table>
                    <TableHeader className="bg-muted/50">
                        <TableRow>
                            <TableHead>Service</TableHead>
                            <TableHead className="text-right">Port</TableHead>
                            <TableHead className="text-right">Status</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {
                            settings.data.services.map((service) => (
                                <TableRow key={service.name} className="hover:bg-transparent">
                                    <TableCell>
                                        <div className="font-medium uppercase">{service.name}</div>
                                        <div className="text-xs text-muted-foreground">{descriptions[service.name]}</div>
                                        {service.error ? <div className="mt-1 text-xs whitespace-normal text-destructive">{service.error}</div> : null}
                                    </TableCell>
                                    <TableCell className="text-right font-mono">{service.port}</TableCell>
                                    <TableCell className="text-right">
                                        {service.error ? <StatusBadge tone="danger">Not running</StatusBadge> : <StatusBadge tone="success">Listening</StatusBadge>}
                                    </TableCell>
                                </TableRow>
                            ))
                        }
                    </TableBody>
                </Table>
            </TableContainer>
        </IconCard>
    );
}