import * as yup from 'yup';
import splitAddresses from '@/util/splitAddresses';

const addressPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

// addressListSchema validates a list of email addresses written one per line, naming the first that is not valid. The
// server sends email on to at most 50 addresses.
const addressListSchema = yup.string().test('addresses', 'Enter valid email addresses', (value, context) => {
    const addresses = splitAddresses(value);
    const invalid = addresses.find((address) => !addressPattern.test(address));

    if (invalid) return context.createError({ message: `${invalid} is not a valid email address` });
    if (addresses.length > 50) return context.createError({ message: 'Use at most 50 addresses' });

    return true;
});

export default addressListSchema;