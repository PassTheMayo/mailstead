'use client';

import { useEffect, useRef, useState } from 'react';

// useNavigationIndicator tells where the current page's link (the one marked aria-current="page") is in a navigation
// (container), for a background that slides from link to link as the page (pathname) changes. It's null until first
// placed, so the current link draws its own background until then. It slides only when another link becomes current,
// staying on the same link when the navigation's layout changes, and fades out on a page without a link, fading back in
// at the next link it's shown at. A new container, such as the sidebar opening over the page on narrow screens, starts
// it again.
export default function useNavigationIndicator(container, pathname) {
    const [indicator, setIndicator] = useState(null);
    const linkRef = useRef(null);

    useEffect(() => {
        if (!container) return;

        const placeIndicator = () => {
            const link = container.querySelector('[aria-current="page"]');
            const moved = link !== linkRef.current;

            linkRef.current = link;

            if (!link) {
                setIndicator((previous) => previous?.visible ? { ...previous, visible: false, slides: false } : previous);

                return;
            }

            const linkRect = link.getBoundingClientRect();
            const containerRect = container.getBoundingClientRect();

            const next = {
                top: linkRect.top - containerRect.top - container.clientTop + container.scrollTop,
                left: linkRect.left - containerRect.left - container.clientLeft + container.scrollLeft,
                width: linkRect.width,
                height: linkRect.height
            };

            setIndicator((previous) => !moved && previous?.visible && Object.keys(next).every((key) => previous[key] === next[key])
                ? previous
                : { ...next, visible: true, slides: moved && Boolean(previous?.visible) });
        };

        // The links move when the navigation or anything in it changes size, such as once the font loads or when the
        // window is resized. The indicator itself is left out, since it changes size as it slides.
        const observer = new ResizeObserver(placeIndicator);

        observer.observe(container);

        for (const child of container.querySelectorAll(':scope > :not([data-slot="navigation-indicator"])')) observer.observe(child);

        placeIndicator();

        return () => observer.disconnect();
    }, [container, pathname]);

    useEffect(() => () => {
        linkRef.current = null;
        setIndicator(null);
    }, [container]);

    return indicator;
}