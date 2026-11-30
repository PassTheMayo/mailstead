'use client';

import { useSearchParams } from 'next/navigation';
import { DomainProvider } from '@/providers/DomainProvider';

// DomainLayout loads the domain the URL's id names for the domain pages
export default function DomainLayout({ children }) {
    const searchParams = useSearchParams();

    return (
        <DomainProvider id={searchParams.get('id')}>
            {children}
        </DomainProvider>
    );
}