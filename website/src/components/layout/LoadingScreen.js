import { Loader2Icon } from 'lucide-react';
import Logo from '@/components/Logo';

export default function LoadingScreen() {
    return (
        <div className="flex min-h-svh flex-col items-center justify-center gap-6">
            <Logo />
            <Loader2Icon className="size-5 animate-spin text-muted-foreground" />
        </div>
    );
}