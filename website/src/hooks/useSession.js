import { useQuery } from '@tanstack/react-query';

// useSession returns who is signed in: { kind: 'user', user } for administrators, { kind: 'mailbox', mailbox } for
// webmail, or null when nobody is
export default function useSession({ enabled = true } = {}) {
    return useQuery({
        queryKey: ['auth', 'me'],
        enabled,
        staleTime: 1000 * 60
    });
}