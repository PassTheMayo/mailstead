'use client';

import { cn } from 'cn';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useState } from 'react';
import NavigationIndicator from '@/components/NavigationIndicator';
import useNavigationIndicator from '@/hooks/useNavigationIndicator';

// The current tab, drawn by the indicator that slides between tabs, or by the current tab itself until the indicator
// is first placed
const ACTIVE_CLASS_NAME = 'bg-background shadow-sm dark:bg-secondary';

// NavigationTabs are the tabs between the pages of a section, such as a domain's, scrolling sideways on narrow screens.
// Each item has its text, the link it goes to, the path it's current on and optionally a count.
export default function NavigationTabs({ label, items }) {
    const pathname = usePathname();
    const [container, setContainer] = useState(null);
    const indicator = useNavigationIndicator(container, pathname);

    return (
        <nav ref={setContainer} aria-label={label} className="scroll-row relative flex w-fit max-w-full items-center gap-0.5 rounded-full border bg-muted/50 p-1">
            <NavigationIndicator indicator={indicator} className={cn('rounded-full', ACTIVE_CLASS_NAME)} />
            {
                items.map((item) => {
                    const active = pathname === item.path;

                    return (
                        <Link
                            href={item.link}
                            className={cn(
                                'relative flex shrink-0 items-center gap-2 rounded-full px-4 py-1.5 text-sm font-medium transition-colors',
                                active ? 'text-foreground' : 'text-muted-foreground hover:text-foreground',
                                active && !indicator ? ACTIVE_CLASS_NAME : null
                            )}
                            aria-current={active ? 'page' : undefined}
                            key={item.path}
                        >
                            {item.text}
                            {
                                item.count !== undefined
                                    ? <span className="rounded-full bg-foreground/8 px-1.5 text-xs text-muted-foreground tabular-nums">{item.count}</span>
                                    : null
                            }
                        </Link>
                    );
                })
            }
        </nav>
    );
}