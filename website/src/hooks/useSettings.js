import { useQuery } from '@tanstack/react-query';

// useSettings loads the server's settings, checking often while its certificate is being issued
export default function useSettings() {
    return useQuery({
        queryKey: ['settings'],
        refetchInterval: (query) => query.state.data?.certificate.status === 'pending' ? 3000 : false,
        throwOnError: true
    });
}