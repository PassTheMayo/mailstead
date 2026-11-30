'use client';

import { MonitorSmartphoneIcon } from 'lucide-react';
import CopyButton from '@/components/CopyButton';
import IconCard from '@/components/IconCard';
import TableContainer from '@/components/TableContainer';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useDomain from '@/hooks/useDomain';
import { useQuery } from '@tanstack/react-query';

// ClientSettingsCard lists what to enter in an email app (Outlook, Apple Mail, Thunderbird, phones) to use a mailbox
export default function ClientSettingsCard() {
    const { data: domain } = useDomain();
    const settings = useQuery({ queryKey: ['settings'], throwOnError: true });

    if (!settings.data) return null;

    const { ports } = settings.data;

    const rows = [
        { protocol: 'IMAP', use: 'Read email (recommended)', ports: [[ports.imaps, 'SSL/TLS'], [ports.imap, 'STARTTLS']] },
        { protocol: 'POP3', use: 'Download email', ports: [[ports.pop3s, 'SSL/TLS'], [ports.pop3, 'STARTTLS']] },
        { protocol: 'SMTP', use: 'Send email', ports: [[ports.submissions, 'SSL/TLS'], [ports.submission, 'STARTTLS']] }
    ];

    return (
        <IconCard title="Email app settings" description="What to enter when adding a mailbox to Outlook, Apple Mail, Thunderbird or a phone" icon={MonitorSmartphoneIcon}>
            <TableContainer>
                <Table>
                    <TableHeader className="bg-muted/50">
                        <TableRow>
                            <TableHead>Protocol</TableHead>
                            <TableHead>Server</TableHead>
                            <TableHead>Port and security</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {
                            rows.map((row) => (
                                <TableRow key={row.protocol} className="hover:bg-transparent">
                                    <TableCell>
                                        <div className="font-medium">{row.protocol}</div>
                                        <div className="text-xs text-muted-foreground">{row.use}</div>
                                    </TableCell>
                                    <TableCell>
                                        <div className="flex items-center gap-1">
                                            <span className="font-mono text-xs">{domain.mail_host}</span>
                                            <CopyButton value={domain.mail_host} label="Copy server" />
                                        </div>
                                    </TableCell>
                                    <TableCell className="text-xs">
                                        {
                                            row.ports.filter(([port]) => port > 0).map(([port, security]) => (
                                                <div key={port}><span className="font-mono">{port}</span> <span className="text-muted-foreground">{security}</span></div>
                                            ))
                                        }
                                    </TableCell>
                                </TableRow>
                            ))
                        }
                    </TableBody>
                </Table>
            </TableContainer>
            <p className="text-xs text-muted-foreground">Sign in with the full email address as the username and the mailbox&apos;s password. Sending needs authentication turned on, with the same details.</p>
        </IconCard>
    );
}