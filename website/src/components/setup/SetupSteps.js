import { cn } from 'cn';
import { CheckIcon } from 'lucide-react';

// SetupSteps lists the steps of the setup wizard, marking the ones done and the current one
export default function SetupSteps({ steps, current }) {
    return (
        <ol className="flex flex-col gap-1">
            {
                steps.map((step, index) => (
                    <li key={step.title} className={cn('flex items-start gap-3 rounded-lg px-3 py-2.5', index === current ? 'bg-background shadow-sm ring-1 ring-border' : '')}>
                        <div
                            className={cn(
                                'mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-full border text-xs font-semibold',
                                index < current ? 'border-primary bg-primary text-primary-foreground' : '',
                                index === current ? 'border-primary text-primary' : '',
                                index > current ? 'text-muted-foreground' : ''
                            )}
                        >
                            {index < current ? <CheckIcon className="size-3.5" /> : index + 1}
                        </div>
                        <div className="min-w-0">
                            <div className={cn('text-sm font-medium', index > current ? 'text-muted-foreground' : '')}>{step.title}</div>
                            <div className="text-xs text-muted-foreground">{step.description}</div>
                        </div>
                    </li>
                ))
            }
        </ol>
    );
}