'use client';

import { CodeIcon } from 'lucide-react';
import CopyButton from '@/components/CopyButton';
import IconCard from '@/components/IconCard';
import TableContainer from '@/components/TableContainer';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useDomain from '@/hooks/useDomain';

const fields = [
    ['from', 'string', 'The sender, such as "Example <hello@domain>". Any address of this domain.'],
    ['to, cc, bcc', 'string or array', 'Recipients, with or without names. At least one is needed.'],
    ['reply_to', 'string or array', 'Optional. Where replies should go.'],
    ['subject', 'string', 'The subject line.'],
    ['text, html', 'string', 'The body as plain text, HTML or both. With only HTML, a plain text version is made from it.'],
    ['attachments', 'array', 'Optional. Each has filename, content (base64) and optionally content_type.']
];

// APIUsageCard explains how to send email through the REST API, with an example for the domain
export default function APIUsageCard() {
    const { data: domain } = useDomain();
    const origin = typeof window === 'undefined' ? '' : window.location.origin;

    const example = [
        `curl -X POST ${origin}/api/v1/send \\`,
        '  -H "Authorization: Bearer YOUR_API_KEY" \\',
        '  -H "Content-Type: application/json" \\',
        '  -d \'{',
        `    "from": "Example <hello@${domain.name}>",`,
        '    "to": ["someone@example.org"],',
        '    "subject": "Hello from the API",',
        '    "html": "<p>It works!</p>"',
        '  }\''
    ].join('\n');

    return (
        <IconCard title="Sending with the REST API" description="Send email from your own apps over HTTPS" icon={CodeIcon}>
            <div className="relative">
                <pre className="overflow-x-auto rounded-lg border bg-muted/50 p-4 pr-12 font-mono text-xs leading-relaxed">{example}</pre>
                <div className="absolute top-2 right-2">
                    <CopyButton value={example} label="Copy example" />
                </div>
            </div>
            <p className="text-sm text-muted-foreground">
                A successful request answers <code className="font-mono text-foreground">202 Accepted</code> with the message ID. Email to other servers is
                signed with DKIM and delivered from the queue, which retries for up to three days.
            </p>
            <TableContainer>
                <Table>
                    <TableHeader className="bg-muted/50">
                        <TableRow>
                            <TableHead>Field</TableHead>
                            <TableHead>Type</TableHead>
                            <TableHead>Description</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {
                            fields.map(([name, type, description]) => (
                                <TableRow key={name} className="hover:bg-transparent">
                                    <TableCell className="font-mono text-xs whitespace-nowrap">{name}</TableCell>
                                    <TableCell className="text-xs whitespace-nowrap text-muted-foreground">{type}</TableCell>
                                    <TableCell className="text-xs whitespace-normal">{description}</TableCell>
                                </TableRow>
                            ))
                        }
                    </TableBody>
                </Table>
            </TableContainer>
        </IconCard>
    );
}