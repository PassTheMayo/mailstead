import { CircleCheckIcon, ClockIcon } from 'lucide-react';
import StatusBadge from '@/components/StatusBadge';

export default function DomainStatusBadge({ domain }) {
    return domain.verified_at
        ? <StatusBadge tone="success" icon={CircleCheckIcon}>Verified</StatusBadge>
        : <StatusBadge tone="warning" icon={ClockIcon}>Setting up</StatusBadge>;
}