import { cn } from 'cn';

// NavigationIndicator is the current page's background in a navigation, placed by useNavigationIndicator (nothing until
// placed): it slides from link to link as the page changes, and fades while no link is current. It goes first in the
// navigation, and the links after it are positioned so they're drawn over it.
export default function NavigationIndicator({ indicator, className }) {
    if (!indicator) return null;

    return (
        <span
            data-slot="navigation-indicator"
            className={cn('pointer-events-none absolute top-0 left-0 duration-200 ease-out motion-reduce:transition-none', indicator.slides ? 'transition-[translate,width,height,opacity]' : 'transition-opacity', indicator.visible ? 'opacity-100' : 'opacity-0', className)}
            style={{ width: indicator.width, height: indicator.height, translate: `${indicator.left}px ${indicator.top}px` }}
            aria-hidden="true"
        />
    );
}