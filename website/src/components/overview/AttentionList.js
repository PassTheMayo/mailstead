import { CircleAlertIcon, ShieldAlertIcon, ShieldCheckIcon, TriangleAlertIcon } from 'lucide-react';
import Link from 'next/link';
import IconCard from '@/components/IconCard';
import { Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '@/components/shadcn/item';

const kinds = {
    domain_unverified: {
        icon: CircleAlertIcon,
        title: (item) => `Finish setting up ${item.name}`,
        description: () => 'Its DNS records have not all been found yet.',
        href: (item) => `/domain/setup?id=${item.domain_id}`
    },
    certificate_failed: {
        icon: ShieldAlertIcon,
        title: (item) => `No TLS certificate for ${item.name}`,
        description: (item) => item.detail,
        href: (item) => `/domain/setup?id=${item.domain_id}`
    },
    service_failed: {
        icon: TriangleAlertIcon,
        title: (item) => `The ${item.name.toUpperCase()} service is not running`,
        description: (item) => item.detail,
        href: () => '/settings'
    }
};

export default function AttentionList({ items }) {
    return (
        <IconCard title="Needs attention" description="Things to fix so email keeps flowing" icon={items.length > 0 ? TriangleAlertIcon : ShieldCheckIcon} iconClassName={items.length > 0 ? 'bg-warning/15 text-warning' : 'bg-success/12 text-success'}>
            {
                items.length > 0
                    ? <div className="flex flex-col gap-2">
                        {
                            items.map((item, index) => {
                                const kind = kinds[item.kind];

                                if (!kind) return null;

                                return (
                                    <Link key={index} href={kind.href(item)}>
                                        <Item variant="muted" className="hover:bg-muted">
                                            <ItemMedia>
                                                <kind.icon className="size-4 text-warning" />
                                            </ItemMedia>
                                            <ItemContent className="min-w-0">
                                                <ItemTitle className="truncate">{kind.title(item)}</ItemTitle>
                                                <ItemDescription className="line-clamp-2">{kind.description(item)}</ItemDescription>
                                            </ItemContent>
                                            <ItemActions className="text-xs text-muted-foreground">Fix</ItemActions>
                                        </Item>
                                    </Link>
                                );
                            })
                        }
                    </div>
                    : <p className="my-auto text-center text-sm text-muted-foreground">Everything is set up and running.</p>
            }
        </IconCard>
    );
}