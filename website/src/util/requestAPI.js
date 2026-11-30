import fetchAPI from '@/util/fetchAPI';
import parseISODates from '@/util/parseISODates';

// requestAPI calls the API and returns its JSON response with dates parsed, or throws an error with the message the
// server gave and the response status
export default async function requestAPI(url, options) {
    const response = await fetchAPI(url, options);

    if (!response.ok) {
        const data = await response.json().catch(() => null);
        const error = new Error(data?.error ?? `The request failed with status ${response.status}`);
        error.status = response.status;

        throw error;
    }

    if (response.status === 204) return null;

    return parseISODates(await response.json());
}