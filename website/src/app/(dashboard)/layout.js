import RequireSession from '@/components/auth/RequireSession';
import AppSidebar from '@/components/layout/AppSidebar';
import { SidebarInset, SidebarProvider } from '@/components/shadcn/sidebar';

export default function DashboardLayout({ children }) {
    return (
        <RequireSession admin>
            <SidebarProvider>
                <AppSidebar />
                <SidebarInset className="md:h-[calc(100svh-1rem)] md:scroll-pt-14 md:overflow-y-auto md:[scrollbar-gutter:stable] md:peer-data-[variant=inset]:ring-1 md:peer-data-[variant=inset]:ring-border">
                    {children}
                </SidebarInset>
            </SidebarProvider>
        </RequireSession>
    );
}