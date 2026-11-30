'use client';

import { useState } from 'react';
import StepActions from '@/components/setup/StepActions';
import { Alert, AlertDescription, AlertTitle } from '@/components/shadcn/alert';

function Row({ label, value }) {
    return (
        <div className="flex flex-col gap-0.5 py-2.5 md:flex-row md:items-center md:justify-between">
            <dt className="text-sm text-muted-foreground">{label}</dt>
            <dd className="break-all font-mono text-sm">{value || '—'}</dd>
        </div>
    );
}

// maskPassword hides the password in a MongoDB connection string
function maskPassword(uri) {
    return uri.replace(/(\/\/[^:/@]+:)[^@]+@/, '$1••••••@');
}

export default function ReviewStep({ values, onBack, onFinish }) {
    const [error, setError] = useState(null);
    const [submitting, setSubmitting] = useState(false);

    const submit = async (event) => {
        event.preventDefault();

        setSubmitting(true);
        setError(null);

        try {
            await onFinish();
        } catch (finishError) {
            setError(finishError.message);
            setSubmitting(false);
        }
    };

    return (
        <form onSubmit={submit} className="flex flex-col gap-6">
            <div>
                <h2 className="text-xl font-semibold tracking-tight">Review and finish</h2>
                <p className="mt-1 text-sm text-muted-foreground">Mailstead saves this to its configuration file, starts the mail services and signs you in.</p>
            </div>
            <dl className="divide-y rounded-lg border px-4">
                <Row label="Database" value={`${maskPassword(values.database.uri)} / ${values.database.name}`} />
                <Row label="Administrator" value={`${values.admin.first_name} ${values.admin.last_name}`} />
                <Row label="Username" value={values.admin.username} />
                <Row label="Hostname" value={values.server.hostname} />
                <Row label="Public IPv4" value={values.server.public_ipv4} />
                <Row label="Public IPv6" value={values.server.public_ipv6} />
                <Row label="Certificate notices" value={values.server.acme_email} />
            </dl>
            {
                error
                    ? <Alert variant="destructive" className="border-destructive/40 bg-destructive/5">
                        <AlertTitle>Setup could not finish</AlertTitle>
                        <AlertDescription>{error}</AlertDescription>
                    </Alert>
                    : null
            }
            <StepActions onBack={onBack} submitLabel="Finish setup" submitting={submitting} />
        </form>
    );
}