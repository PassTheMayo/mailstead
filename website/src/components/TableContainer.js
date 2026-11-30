import { cn } from 'cn';

export default function TableContainer({ className = '', children }) {
    return (
        <div className={cn('overflow-hidden rounded-lg border', className)}>
            {children}
        </div>
    );
}