import { useEffect, useRef, useState } from 'react';

// useElementWidth returns a ref to attach and the element's current width, for drawing charts to fit
export default function useElementWidth() {
    const ref = useRef(null);
    const [width, setWidth] = useState(0);

    useEffect(() => {
        if (!ref.current) return;

        const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
        observer.observe(ref.current);

        return () => observer.disconnect();
    }, []);

    return [ref, width];
}