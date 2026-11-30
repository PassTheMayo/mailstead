const isRawBody = (body) => typeof body === 'string' || body instanceof FormData || body instanceof URLSearchParams || body instanceof Blob || body instanceof ArrayBuffer || ArrayBuffer.isView(body) || body instanceof ReadableStream;

export default function fetchAPI(url, { body, headers, ...options } = {}) {
    if (body === undefined || body === null || isRawBody(body)) return fetch(url, { ...options, headers, body });

    const jsonHeaders = new Headers(headers);
    if (!jsonHeaders.has('Content-Type')) jsonHeaders.set('Content-Type', 'application/json');

    return fetch(url, { ...options, headers: jsonHeaders, body: JSON.stringify(body) });
}