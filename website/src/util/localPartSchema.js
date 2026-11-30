import * as yup from 'yup';

// localPartSchema validates the part of a new address before the @, as the server accepts it
const localPartSchema = yup.string().trim().lowercase().max(64, 'Use at most 64 characters').matches(/^[a-z0-9_+-]+(\.[a-z0-9_+-]+)*$/, 'Use letters, digits and . _ - +, without a dot at the start or end');

export default localPartSchema;