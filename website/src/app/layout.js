import '@/styles/global.css';

import { DM_Sans, Inter, JetBrains_Mono } from 'next/font/google';
import { Toaster } from '@/components/shadcn/sonner';
import { TooltipProvider } from '@/components/shadcn/tooltip';
import { ConfirmProvider } from '@/providers/ConfirmProvider';
import { QueryProvider } from '@/providers/QueryProvider';
import { ThemeProvider } from '@/providers/ThemeProvider';

const interFont = Inter({
    variable: '--font-inter',
    display: 'swap',
    subsets: ['latin']
});

const headingFont = DM_Sans({
    variable: '--font-dm-sans',
    display: 'swap',
    subsets: ['latin']
});

const monoFont = JetBrains_Mono({
    variable: '--font-jetbrains-mono',
    display: 'swap',
    subsets: ['latin']
});

export const metadata = {
    title: {
        default: 'Mailstead',
        template: '%s - Mailstead'
    },
    description: 'Your own mail server: domains, mailboxes, webmail and sending, all in one place.',
    robots: {
        index: false,
        follow: false
    }
};

export default function RootLayout({ children }) {
    return (
        <html className={`${interFont.variable} ${headingFont.variable} ${monoFont.variable}`} lang="en" suppressHydrationWarning>
            <body className="font-sans">
                <ThemeProvider attribute="class" defaultTheme="system" enableSystem disableTransitionOnChange>
                    <QueryProvider>
                        <TooltipProvider>
                            <ConfirmProvider>
                                {children}
                            </ConfirmProvider>
                        </TooltipProvider>
                    </QueryProvider>
                    <Toaster richColors position="bottom-right" />
                </ThemeProvider>
            </body>
        </html>
    );
}