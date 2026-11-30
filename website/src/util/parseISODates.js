export default function parseISODates(value) {
    const iso8601Regex = /^(?:[1-9]\d{3}-(?:(?:0[1-9]|1[0-2])-(?:0[1-9]|1\d|2[0-8])|(?:0[13-9]|1[0-2])-(?:29|30)|(?:0[13578]|1[02])-31)|(?:[1-9]\d(?:0[48]|[2468][048]|[13579][26])|(?:[2468][048]|[13579][26])00)-02-29)T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?(?:Z|[+-][01]\d:[0-5]\d)$/;

    if (typeof value === 'string' && iso8601Regex.test(value)) {
        const date = new Date(value);

        return isNaN(date.getTime()) ? value : date;
    }

    if (Array.isArray(value)) {
        return value.map(parseISODates);
    }

    if (value !== null && typeof value === 'object') {
        return Object.fromEntries(
            Object.entries(value).map(([key, val]) => [key, parseISODates(val)])
        );
    }

    return value;
}