import { Suspense } from 'react';
import DomainLayout from '@/components/domain/shared/DomainLayout';

export default function Layout({ children }) {
    return (
        <Suspense fallback={null}>
            <DomainLayout>
                {children}
            </DomainLayout>
        </Suspense>
    );
}