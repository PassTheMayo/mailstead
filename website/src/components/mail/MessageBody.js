'use client';

import { ImageIcon } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { Button } from '@/components/shadcn/button';

const remoteContentPattern = /\b(src|background|srcset)\s*=\s*["']?\s*(https?:)?\/\/|url\(\s*["']?\s*(https?:)?\/\//i;
const urlPattern = /(https?:\/\/[^\s<>"]+[^\s<>".,;:!?)\]])/g;

// frameDocument wraps an email's HTML for a sandboxed frame. Its content security policy blocks scripts and, until the
// reader allows them, remote images and styles, which senders use to see when an email is opened.
function frameDocument(html, allowRemote) {
    const remote = allowRemote ? 'https: http:' : '';
    const cleaned = html.replace(/<meta[^>]+http-equiv[^>]*>/gi, '').replace(/<base[^>]*>/gi, '');

    return `<!doctype html><html><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data: ${remote}; style-src 'unsafe-inline' ${remote}; font-src data: ${remote}">
<base target="_blank">
<style>html,body{margin:0;background:#fff;color:#18181b}body{padding:20px;font:14px/1.55 -apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;overflow-wrap:anywhere}img{max-width:100%;height:auto}a{color:#346fb8}</style>
</head><body>${cleaned}</body></html>`;
}

function HTMLBody({ html }) {
    const frame = useRef(null);
    const [height, setHeight] = useState(240);
    const [allowRemote, setAllowRemote] = useState(false);
    const hasRemote = remoteContentPattern.test(html);

    useEffect(() => {
        setAllowRemote(false);
    }, [html]);

    const measure = () => {
        const document = frame.current?.contentDocument;

        if (!document) return;

        setHeight(document.documentElement.scrollHeight);

        const observer = new ResizeObserver(() => setHeight(document.documentElement.scrollHeight));
        observer.observe(document.body);
    };

    return (
        <div className="flex flex-col gap-3">
            {
                hasRemote && !allowRemote
                    ? <div className="flex flex-col gap-2 rounded-lg border bg-muted/40 px-3 py-2 text-sm text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
                        <span className="flex items-center gap-2">
                            <ImageIcon className="size-4 shrink-0" />
                            Remote images are hidden, so the sender cannot tell that you opened this email.
                        </span>
                        <Button variant="outline" size="sm" onClick={() => setAllowRemote(true)}>Show Images</Button>
                    </div>
                    : null
            }
            <iframe
                ref={frame}
                title="Email content"
                sandbox="allow-same-origin allow-popups allow-popups-to-escape-sandbox"
                srcDoc={frameDocument(html, allowRemote)}
                onLoad={measure}
                className="w-full rounded-lg border bg-white"
                style={{ height }}
            />
        </div>
    );
}

// TextBody shows a plain text email, with its links clickable
function TextBody({ text }) {
    const parts = text.split(urlPattern);

    return (
        <div className="text-sm leading-relaxed break-words whitespace-pre-wrap">
            {
                parts.map((part, index) => index % 2 === 1
                    ? <a key={index} href={part} target="_blank" rel="noopener noreferrer" className="text-primary underline-offset-2 hover:underline">{part}</a>
                    : part)
            }
        </div>
    );
}

export default function MessageBody({ html, text }) {
    if (html) return <HTMLBody html={html} />;
    if (text) return <TextBody text={text} />;

    return <p className="text-sm text-muted-foreground italic">This email has no text.</p>;
}