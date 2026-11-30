'use client';

import { ServerIcon } from 'lucide-react';
import CopyButton from '@/components/CopyButton';
import IconCard from '@/components/IconCard';
import TableContainer from '@/components/TableContainer';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useDomain from '@/hooks/useDomain';
import { useQuery } from '@tanstack/react-query';

// SMTPUsageCard lists what to enter in an app that sends through an SMTP server, signing in as the domain with an API key
export default function SMTPUsageCard() {
    const { data: domain } = useDomain();
    const settings = useQuery({ queryKey: ['settings'], throwOnError: true });

    if (!settings.data) return null;

    const { ports } = settings.data;

    const copyable = (value, label) => (
        <div className="flex items-center gap-1">
            <span className="font-mono">{value}</span>
            <CopyButton value={value} label={label} />
        </div>
    );

    const portsAndSecurity = [[ports.submissions, 'SSL/TLS'], [ports.submission, 'STARTTLS']].filter(([port]) => port > 0).map(([port, security]) => (
        <div key={port}><span className="font-mono">{port}</span> <span className="text-muted-foreground">{security}</span></div>
    ));

    const rows = [
        ['Server', copyable(domain.mail_host, 'Copy server')],
        ['Port and security', portsAndSecurity],
        ['Username', copyable(domain.name, 'Copy username')],
        ['Password', 'An API key from above'],
        ['From address', `Any address at ${domain.name}, such as alerts@${domain.name}`]
    ];

    return (
        <IconCard title="Sending with SMTP" description="For apps that send through an SMTP server instead of an API" icon={ServerIcon}>
            <TableContainer>
                <Table>
                    <TableHeader className="bg-muted/50">
                        <TableRow>
                            <TableHead>Setting</TableHead>
                            <TableHead>Value</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {
                            rows.map(([setting, value]) => (
                                <TableRow key={setting} className="hover:bg-transparent">
                                    <TableCell className="font-medium whitespace-nowrap">{setting}</TableCell>
                                    <TableCell className="text-xs whitespace-normal">{value}</TableCell>
                                </TableRow>
                            ))
                        }
                    </TableBody>
                </Table>
            </TableContainer>
            <p className="text-xs text-muted-foreground">
                Sending needs authentication over an encrypted connection. Replies to addresses without a mailbox are rejected, unless the domain has a catch-all
                mailbox, chosen on the Settings tab, which receives them.
            </p>
        </IconCard>
    );
}