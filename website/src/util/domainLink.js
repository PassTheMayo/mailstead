import isDomainSetUp from '@/util/isDomainSetUp';

// domainLink is the page a domain opens on: its overview once it is set up, and its setup page until then
export default function domainLink(domain) {
    return isDomainSetUp(domain) ? `/domain?id=${domain.id}` : `/domain/setup?id=${domain.id}`;
}