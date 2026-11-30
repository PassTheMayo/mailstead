'use client';

import { createContext } from 'react';
import hasPendingCertificate from '@/util/hasPendingCertificate';
import { useQuery } from '@tanstack/react-query';

export const DomainContext = createContext(null);

// DomainProvider loads the domain the domain pages show, which they read with useDomain
export function DomainProvider({ id, children }) {
    const query = useQuery({
        queryKey: ['domains', id],
        enabled: Boolean(id),
        refetchInterval: (query) => query.state.data && hasPendingCertificate(query.state.data) ? 3000 : 30000
    });

    return (
        <DomainContext.Provider value={{ id, ...query }}>
            {children}
        </DomainContext.Provider>
    );
}