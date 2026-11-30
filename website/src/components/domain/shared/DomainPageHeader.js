'use client';

import PageHeader from '@/components/layout/PageHeader';
import useDomain from '@/hooks/useDomain';
import domainLink from '@/util/domainLink';

// DomainPageHeader is the header of a domain page, with the domain in the breadcrumb
export default function DomainPageHeader({ page = null }) {
    const { id, data } = useDomain();
    const name = data?.name ?? 'Domain';

    return (
        <PageHeader
            breadcrumb={
                page
                    ? [
                        { text: 'Domains', link: '/domains' },
                        { text: name, link: data ? domainLink(data) : `/domain?id=${id}` },
                        { text: page }
                    ]
                    : [
                        { text: 'Domains', link: '/domains' },
                        { text: name }
                    ]
            }
        />
    );
}