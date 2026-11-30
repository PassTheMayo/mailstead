'use client';

import queryClient from '@/util/queryClient';
import { QueryClientProvider } from '@tanstack/react-query';

export function QueryProvider({ children }) {
    return (
        <QueryClientProvider client={queryClient}>
            {children}
        </QueryClientProvider>
    );
}