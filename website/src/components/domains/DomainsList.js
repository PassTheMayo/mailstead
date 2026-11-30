'use client';

import { ChevronRightIcon, GlobeIcon, PlusIcon } from 'lucide-react';
import Link from 'next/link';
import { useState } from 'react';
import SearchInput from '@/components/SearchInput';
import CreateDomainDialog from '@/components/domains/CreateDomainDialog';
import DomainStatusBadge from '@/components/domain/shared/DomainStatusBadge';
import { Button } from '@/components/shadcn/button';
import { Card, CardContent } from '@/components/shadcn/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import { Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '@/components/shadcn/item';
import domainLink from '@/util/domainLink';
import { Skeleton } from '@/components/shadcn/skeleton';
import pluralize from '@/util/pluralize';
import { useQuery } from '@tanstack/react-query';

export default function DomainsList() {
    const [search, setSearch] = useState('');
    const [creating, setCreating] = useState(false);
    const domains = useQuery({ queryKey: ['domains'], throwOnError: true });

    const filtered = (domains.data ?? []).filter((domain) => domain.name.includes(search.trim().toLowerCase()));

    return (
        <Card>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                    <SearchInput value={search} onChange={setSearch} placeholder="Search domains" />
                    <Button className="w-full md:w-auto" onClick={() => setCreating(true)}>
                        <PlusIcon data-icon="inline-start" />
                        Add Domain
                    </Button>
                </div>
                {
                    !domains.data
                        ? <div className="flex flex-col gap-2">
                            {[0, 1, 2].map((index) => <Skeleton key={index} className="h-16" />)}
                        </div>
                        : filtered.length > 0
                            ? <div className="flex flex-col gap-2">
                                {
                                    filtered.map((domain) => (
                                        <Link key={domain.id} href={domainLink(domain)}>
                                            <Item variant="muted" className="hover:bg-muted">
                                                <ItemMedia className="flex size-9 items-center justify-center rounded-lg bg-background ring-1 ring-border">
                                                    <GlobeIcon className="size-4 text-muted-foreground" />
                                                </ItemMedia>
                                                <ItemContent className="min-w-0">
                                                    <ItemTitle className="truncate">{domain.name}</ItemTitle>
                                                    <ItemDescription>{pluralize(domain.mailbox_count, 'mailbox', 'mailboxes')} · {domain.mail_host}</ItemDescription>
                                                </ItemContent>
                                                <ItemActions>
                                                    <DomainStatusBadge domain={domain} />
                                                    <ChevronRightIcon className="size-4 text-muted-foreground" />
                                                </ItemActions>
                                            </Item>
                                        </Link>
                                    ))
                                }
                            </div>
                            : <Empty className="border border-dashed">
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <GlobeIcon />
                                    </EmptyMedia>
                                    <EmptyTitle>{search ? 'No matching domains' : 'No domains yet'}</EmptyTitle>
                                    <EmptyDescription>{search ? 'No domain matches your search.' : 'Add the domain your email addresses end with to get started.'}</EmptyDescription>
                                </EmptyHeader>
                                {
                                    search
                                        ? null
                                        : <EmptyContent>
                                            <Button onClick={() => setCreating(true)}>
                                                <PlusIcon data-icon="inline-start" />
                                                Add Domain
                                            </Button>
                                        </EmptyContent>
                                }
                            </Empty>
                }
            </CardContent>
            <CreateDomainDialog open={creating} onOpenChange={setCreating} />
        </Card>
    );
}