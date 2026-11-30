// hasPendingCertificate tells whether any of a domain's TLS certificates is being requested: its mail host's, or one for
// a name email apps look up its settings at
export default function hasPendingCertificate(domain) {
    const certificates = [domain.certificate, ...Object.values(domain.autoconfig_certificates ?? {})];

    return certificates.some((certificate) => certificate.status === 'pending');
}