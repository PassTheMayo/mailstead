import { cn } from 'cn';
import { ShieldAlertIcon, ShieldXIcon } from 'lucide-react';
import StatusBadge from '@/components/StatusBadge';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/shadcn/tooltip';

const checks = [
    { key: 'spf', label: 'SPF', help: 'whether the server it came from may send for the sender\'s domain' },
    { key: 'dkim', label: 'DKIM', help: 'whether the sender\'s domain signed it' },
    { key: 'dmarc', label: 'DMARC', help: 'whether SPF or DKIM passed for the domain in the From address' }
];

// AuthResults warns about the authentication checks a received email did not pass, so readers can spot forged
// senders; checks that passed are not shown
export default function AuthResults({ auth, className = '' }) {
    const failed = checks.filter((check) => auth && auth[check.key] !== 'pass');

    if (failed.length < 1) return null;

    return (
        <div className={cn('flex flex-wrap items-center gap-1.5', className)}>
            {
                failed.map((check) => {
                    const result = auth[check.key];
                    const failure = result === 'fail' || result === 'softfail';

                    return (
                        <Tooltip key={check.key}>
                            <TooltipTrigger asChild>
                                <StatusBadge tone={failure ? 'danger' : 'warning'} icon={failure ? ShieldXIcon : ShieldAlertIcon}>
                                    {check.label} {result}
                                </StatusBadge>
                            </TooltipTrigger>
                            <TooltipContent>{check.label} checks {check.help}.</TooltipContent>
                        </Tooltip>
                    );
                })
            }
        </div>
    );
}