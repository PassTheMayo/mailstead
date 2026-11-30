import { ArrowLeftIcon, Loader2Icon } from 'lucide-react';
import { Button } from '@/components/shadcn/button';

// StepActions are the Back and Continue buttons at the bottom of a setup step
export default function StepActions({ onBack = null, submitLabel = 'Continue', submitting = false, disabled = false }) {
    return (
        <div className="flex items-center justify-between gap-3 border-t pt-5">
            {
                onBack
                    ? <Button type="button" variant="ghost" onClick={onBack}>
                        <ArrowLeftIcon data-icon="inline-start" />
                        Back
                    </Button>
                    : <span />
            }
            <Button type="submit" size="lg" disabled={submitting || disabled}>
                {submitting ? <Loader2Icon data-icon="inline-start" className="animate-spin" /> : null}
                {submitLabel}
            </Button>
        </div>
    );
}