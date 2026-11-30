import { KeyRoundIcon } from 'lucide-react';
import IconCard from '@/components/IconCard';
import ChangePasswordForm from '@/components/auth/ChangePasswordForm';

export default function ChangePasswordCard() {
    return (
        <IconCard title="Change password" description="Your other devices are signed out afterwards" icon={KeyRoundIcon}>
            <ChangePasswordForm />
        </IconCard>
    );
}