import { format } from 'date-fns';
import formatAddress from '@/util/formatAddress';

// prefixSubject adds Re: or Fwd: to a subject that does not start with it yet
function prefixSubject(prefix, subject = '') {
    return subject.toLowerCase().startsWith(prefix.toLowerCase()) ? subject : `${prefix} ${subject}`.trim();
}

// bodyText is an email's text, from its HTML when it has no plain text version
function bodyText(detail) {
    if (detail.text) return detail.text;
    if (!detail.html) return '';

    return new DOMParser().parseFromString(detail.html, 'text/html').body.textContent?.trim() ?? '';
}

function addressList(addresses, exclude = []) {
    return addresses.filter((address) => !exclude.includes(address.address.toLowerCase())).map(formatAddress).join(', ');
}

// composeDraft works out the fields of a reply, reply to all or forward of an email, or of a new email
export default function composeDraft(mode, detail, ownAddress) {
    const empty = { to: '', cc: '', bcc: '', subject: '', text: '', in_reply_to: '', references: '', answered_id: '' };

    if (mode === 'new' || !detail) return empty;

    const message = detail.message;
    const sender = detail.reply_to.length > 0 ? detail.reply_to : message.from ? [message.from] : [];
    const date = format(message.date ?? message.received_at, 'PPpp');
    const original = bodyText(detail);

    if (mode === 'forward') {
        return {
            ...empty,
            subject: prefixSubject('Fwd:', message.subject),
            text: [
                '',
                '',
                '---------- Forwarded message ----------',
                `From: ${formatAddress(message.from)}`,
                `Date: ${date}`,
                `Subject: ${message.subject}`,
                `To: ${addressList(message.to)}`,
                '',
                original
            ].join('\n')
        };
    }

    const quoted = original.split('\n').map((line) => `> ${line}`).join('\n');
    const own = [ownAddress.toLowerCase()];
    const to = mode === 'replyAll'
        ? addressList([...sender, ...message.to.filter((address) => !sender.some((item) => item.address === address.address))], own)
        : addressList(sender);

    return {
        ...empty,
        to,
        cc: mode === 'replyAll' ? addressList(message.cc, own) : '',
        subject: prefixSubject('Re:', message.subject),
        text: `\n\nOn ${date}, ${formatAddress(message.from)} wrote:\n${quoted}`,
        in_reply_to: message.message_id,
        references: [...detail.references, message.message_id].filter(Boolean).join(' '),
        answered_id: message.id
    };
}