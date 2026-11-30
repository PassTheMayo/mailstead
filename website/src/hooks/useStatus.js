import { useQuery } from '@tanstack/react-query';

// useStatus tells whether the server has been set up yet
export default function useStatus() {
    return useQuery({ queryKey: ['status'], staleTime: Infinity });
}