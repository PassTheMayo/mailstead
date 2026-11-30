import { format, isThisYear, isToday } from 'date-fns';

// formatMessageDate shows when an email arrived as compactly as lists need: the time today, the day this year, or the
// full date before that
export default function formatMessageDate(date) {
    if (!date) return '';
    if (isToday(date)) return format(date, 'p');
    if (isThisYear(date)) return format(date, 'MMM d');

    return format(date, 'P');
}