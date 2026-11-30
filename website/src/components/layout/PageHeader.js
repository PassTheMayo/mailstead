'use client';

import Link from 'next/link';
import { Fragment } from 'react';
import ThemeToggle from '@/components/layout/ThemeToggle';
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from '@/components/shadcn/breadcrumb';
import { Separator } from '@/components/shadcn/separator';
import { SidebarTrigger } from '@/components/shadcn/sidebar';

export default function PageHeader({ breadcrumb = [] }) {
    return (
        <header className="sticky top-0 z-40 flex h-14 shrink-0 items-center gap-2 border-b bg-background/85 px-4 backdrop-blur-lg">
            <SidebarTrigger className="-ml-1 text-muted-foreground hover:text-foreground" />
            <Separator orientation="vertical" className="mr-2 data-vertical:h-4 data-vertical:self-auto" />
            <Breadcrumb className="min-w-0">
                <BreadcrumbList className="flex-nowrap">
                    {
                        breadcrumb.map((item, index) => (
                            <Fragment key={index}>
                                <BreadcrumbItem className={index + 1 < breadcrumb.length ? 'hidden md:inline-flex' : 'truncate'}>
                                    {
                                        index + 1 >= breadcrumb.length || !item.link
                                            ? <BreadcrumbPage className="truncate">{item.text}</BreadcrumbPage>
                                            : <BreadcrumbLink asChild>
                                                <Link href={item.link}>{item.text}</Link>
                                            </BreadcrumbLink>
                                    }
                                </BreadcrumbItem>
                                {
                                    index + 1 < breadcrumb.length
                                        ? <BreadcrumbSeparator className="hidden md:block" />
                                        : null
                                }
                            </Fragment>
                        ))
                    }
                </BreadcrumbList>
            </Breadcrumb>
            <div className="ml-auto flex items-center gap-1">
                <ThemeToggle />
            </div>
        </header>
    );
}