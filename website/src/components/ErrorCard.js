'use client';

import { TriangleAlertIcon } from 'lucide-react';
import { Alert, AlertDescription, AlertTitle } from '@/components/shadcn/alert';

export default function ErrorCard({
    error,
    title = 'Something went wrong',
    description = 'This part of the page could not be loaded.'
}) {
    return (
        <Alert variant="destructive" className="border-destructive/40 bg-destructive/5 p-4">
            <TriangleAlertIcon />
            <AlertTitle>{title}</AlertTitle>
            <AlertDescription>{error?.message ? `${description} ${error.message}` : description}</AlertDescription>
        </Alert>
    );
}