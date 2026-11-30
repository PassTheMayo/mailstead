// isDomainSetUp tells whether a domain is through every setup step: its DNS records found, its TLS certificate issued
// and a mailbox created
export default function isDomainSetUp(domain) {
    return Boolean(domain.verified_at) && domain.certificate.status === 'issued' && domain.mailbox_count > 0;
}