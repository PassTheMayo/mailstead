import * as yup from 'yup';
import splitAddresses from '@/util/splitAddresses';

const domainPattern = /^([\p{L}\p{N}]([\p{L}\p{N}-]*[\p{L}\p{N}])?\.)+[\p{L}\p{N}-]{2,}\.?$/u;

// domainListSchema validates a list of domain names written one per line, naming the first that is not valid. The
// server keeps at most 50, and checks international names more closely.
const domainListSchema = yup.string().test('domains', 'Enter valid domain names', (value, context) => {
    const domains = splitAddresses(value);
    const invalid = domains.find((domain) => !domainPattern.test(domain));

    if (invalid) return context.createError({ message: `${invalid} is not a domain name, such as example.com` });
    if (domains.length > 50) return context.createError({ message: 'Use at most 50 domains' });

    return true;
});

export default domainListSchema;