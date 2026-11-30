import { useRouter } from 'next/navigation';
import { toast } from 'sonner';
import fetchAPI from '@/util/fetchAPI';
import { useQueryClient } from '@tanstack/react-query';

// useSignOut returns a function that ends the session and goes to the sign-in page
export default function useSignOut() {
    const router = useRouter();
    const queryClient = useQueryClient();

    return async () => {
        const response = await fetchAPI('/api/auth/logout', { method: 'POST' });

        if (!response.ok) {
            toast.error('Could not sign out. Try again.');

            return;
        }

        queryClient.removeQueries({ queryKey: ['auth'] });
        router.replace('/login');
    };
}