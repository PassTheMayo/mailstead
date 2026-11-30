// queryURL turns a query key into its API URL: the parts before the first object are the path, and that object's
// entries are the query string, so ['domains', id, { page: 2 }] is /api/domains/<id>?page=2
export default function queryURL(queryKey) {
    const searchParamsIndex = queryKey.findIndex((part) => typeof part === 'object' && part !== null);
    const pathParts = searchParamsIndex >= 0 ? queryKey.slice(0, searchParamsIndex) : queryKey;
    const params = new URLSearchParams();

    if (searchParamsIndex >= 0) {
        for (const [key, value] of Object.entries(queryKey[searchParamsIndex])) {
            if (value !== undefined && value !== null && value !== '') params.set(key, value.toString());
        }
    }

    return `/api/${pathParts.map(encodeURIComponent).join('/')}${params.size > 0 ? `?${params.toString()}` : ''}`;
}