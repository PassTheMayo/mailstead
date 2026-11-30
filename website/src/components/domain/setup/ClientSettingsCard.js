'use client';

import { MonitorSmartphoneIcon } from 'lucide-react';
import CopyButton from '@/components/CopyButton';
import IconCard from '@/components/IconCard';
import StatusBadge from '@/components/StatusBadge';
import TableContainer from '@/components/TableContainer';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useDomain from '@/hooks/useDomain';
import { useQuery } from '@tanstack/react-query';

// automaticSetups are the email apps that look up a domain's settings by themselves, by the ID of the DNS record that
// leads the name they look them up at to this server
const automaticSetups = [
    { record: 'autoconfig', apps: 'Thunderbird and many other apps' },
    { record: 'autodiscover', apps: 'Outlook' }
];

// automaticSetupStatus is how far a domain is from email apps looking up its settings at the name of one of its
// autoconfig records, which they can once the record is found and the name has its TLS certificate
function automaticSetupStatus(domain, record) {
    const found = domain.dns_check?.records.some((result) => result.id === record && result.status === 'pass');
    const certificate = domain.autoconfig_certificates?.[record];

    if (!found) return { label: 'Not set up', tone: 'neutral' };
    if (certificate?.status === 'issued') return { label: 'Active', tone: 'success' };
    if (certificate?.status === 'pending') return { label: 'Requesting', tone: 'info' };
    if (certificate?.status === 'failed') return { label: 'Failed', tone: 'danger', error: certificate.error };

    return { label: 'Record found', tone: 'neutral' };
}

// ClientSettingsCard lists what to enter in an email app (Outlook, Apple Mail, Thunderbird, phones) to use a mailbox,
// and whether the apps that look the settings up by themselves can find them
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
            <TableContainer>
                <Table>
                    <TableHeader className="bg-muted/50">
                        <TableRow>
                            <TableHead>Automatic setup</TableHead>
                            <TableHead className="text-right">Status</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {
                            automaticSetups.map((setup) => {
                                const status = automaticSetupStatus(domain, setup.record);

                                return (
                                    <TableRow key={setup.record} className="hover:bg-transparent">
                                        <TableCell className="align-top whitespace-normal">
                                            <div className="font-medium">{setup.apps}</div>
                                            <div className="font-mono text-xs text-muted-foreground">{domain.records.find((record) => record.id === setup.record)?.name}</div>
                                            {
                                                status.error
                                                    ? <div className="mt-2 rounded-md bg-muted px-2.5 py-2 text-xs">
                                                        <div className="break-words">Let&apos;s Encrypt could not issue its certificate: {status.error}</div>
                                                        <div className="mt-1 text-muted-foreground">Choose Check Records above to try again.</div>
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
                Once the autoconfig and autodiscover records above are found and the domain is verified, Mailstead gets a TLS certificate for each
                name, and these apps fill in the settings by themselves from just the email address and password.
            </p>
        </IconCard>
    );
}