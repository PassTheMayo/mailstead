import { CompassIcon } from 'lucide-react';
import Link from 'next/link';
import { Button } from '@/components/shadcn/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';

export const metadata = {
    title: 'Page Not Found'
};

export default function NotFound() {
    return (
        <div className="flex min-h-svh items-center justify-center p-4">
            <Empty>
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <CompassIcon />
                    </EmptyMedia>
                    <EmptyTitle>Page not found</EmptyTitle>
                    <EmptyDescription>The page you were looking for does not exist.</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                    <Button asChild>
                        <Link href="/">Go to the dashboard</Link>
                    </Button>
                </EmptyContent>
            </Empty>
        </div>
    );
}