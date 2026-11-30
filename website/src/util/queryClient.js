import queryURL from '@/util/queryURL';
import requestAPI from '@/util/requestAPI';
import { QueryCache, QueryClient } from '@tanstack/react-query';

const queryClient = new QueryClient({
    queryCache: new QueryCache({
        onError: (error) => {
            // A session that ended while the page was open signs the page out, which sends it back to sign in
            if (error.status === 401) queryClient.setQueryData(['auth', 'me'], null);
        }
    }),
    defaultOptions: {
        queries: {
            queryFn: async ({ queryKey, signal }) => {
                try {
                    return await requestAPI(queryURL(queryKey), { signal });
                } catch (error) {
                    if (error.status === 404) return null;

                    throw error;
                }
            },
            refetchOnWindowFocus: false,
            staleTime: 1000 * 5,
            retry: (failureCount, error) => error.status === undefined && failureCount < 2
        }
    }
});

export default queryClient;