import { ChevronLeftIcon, ChevronRightIcon } from 'lucide-react';
import { Button } from '@/components/shadcn/button';

export default function Pagination({ page, pageSize, total, onChange }) {
    const pages = Math.max(1, Math.ceil(total / pageSize));

    if (pages <= 1) return null;

    return (
        <div className="flex items-center justify-between gap-3 text-sm text-muted-foreground">
            <span>Page {page} of {pages} · {total.toLocaleString()} total</span>
            <div className="flex items-center gap-2">
                <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => onChange(page - 1)}>
                    <ChevronLeftIcon data-icon="inline-start" />
                    Previous
                </Button>
                <Button variant="outline" size="sm" disabled={page >= pages} onClick={() => onChange(page + 1)}>
                    Next
                    <ChevronRightIcon data-icon="inline-end" />
                </Button>
            </div>
        </div>
    );
}