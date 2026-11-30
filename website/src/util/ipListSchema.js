import * as yup from 'yup';
import splitAddresses from '@/util/splitAddresses';

const ipv4Pattern = /^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}(\/(3[0-2]|[12]?\d))?$/;
const ipv6Pattern = /^[0-9a-f.]*:[0-9a-f:.]*(\/(12[0-8]|1[01]\d|[1-9]?\d))?$/i;

// ipListSchema validates a list of IP addresses and CIDR ranges written one per line, naming the first that is not
// valid. The server keeps at most 50, and checks IPv6 addresses more closely.
const ipListSchema = yup.string().test('ips', 'Enter valid IP addresses', (value, context) => {
    const entries = splitAddresses(value);
    const invalid = entries.find((entry) => !ipv4Pattern.test(entry) && !ipv6Pattern.test(entry));

    if (invalid) return context.createError({ message: `${invalid} is not an IP address or a range such as 203.0.113.0/24` });
    if (entries.length > 50) return context.createError({ message: 'Use at most 50 addresses and ranges' });

    return true;
});

export default ipListSchema;