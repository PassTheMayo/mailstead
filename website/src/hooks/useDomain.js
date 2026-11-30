import { useContext } from 'react';
import { DomainContext } from '@/providers/DomainProvider';

export default function useDomain() {
    return useContext(DomainContext);
}