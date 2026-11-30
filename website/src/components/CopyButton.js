'use client';

import { CheckIcon, CopyIcon } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { Button } from '@/components/shadcn/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/shadcn/tooltip';

export default function CopyButton({ value, label = 'Copy' }) {
    const [copied, setCopied] = useState(false);

    const copy = async () => {
        try {
            await navigator.clipboard.writeText(value);

            setCopied(true);
            setTimeout(() => setCopied(false), 1500);
        } catch {
            toast.error('Your browser did not allow copying. Select the text and copy it instead.');
        }
    };

    return (
        <Tooltip>
            <TooltipTrigger asChild>
                <Button type="button" variant="ghost" size="icon-sm" onClick={copy} aria-label={label}>
                    {copied ? <CheckIcon className="text-success" /> : <CopyIcon />}
                </Button>
            </TooltipTrigger>
            <TooltipContent>{copied ? 'Copied' : label}</TooltipContent>
        </Tooltip>
    );
}