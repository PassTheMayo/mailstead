import { cn } from 'cn';
import { SearchIcon } from 'lucide-react';
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/shadcn/input-group';

export default function SearchInput({ value, onChange, placeholder = 'Search', className = '' }) {
    return (
        <InputGroup className={cn('w-full md:max-w-xs', className)}>
            <InputGroupAddon>
                <SearchIcon />
            </InputGroupAddon>
            <InputGroupInput value={value} onChange={(event) => onChange(event.target.value)} placeholder={placeholder} />
        </InputGroup>
    );
}