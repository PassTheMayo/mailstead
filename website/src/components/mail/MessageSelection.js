'use client';

import { MailsIcon } from 'lucide-react';
import MessageSelectionActions from '@/components/mail/MessageSelectionActions';
import { Button } from '@/components/shadcn/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/shadcn/empty';
import pluralize from '@/util/pluralize';

// MessageSelection takes the place of the open email while emails are checked in the list, to act on them together
export default function MessageSelection({ folders, selected, onClear }) {
    return (
        <Empty className="h-full">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <MailsIcon />
                </EmptyMedia>
                <EmptyTitle>{pluralize(selected.length, 'email')} selected</EmptyTitle>
                <EmptyDescription>Move them to another folder or delete them together.</EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
                <div className="flex flex-wrap justify-center gap-2">
                    <MessageSelectionActions folders={folders} selected={selected} onDone={onClear} />
                </div>
                <Button variant="ghost" size="sm" className="text-muted-foreground" onClick={onClear}>Clear selection</Button>
            </EmptyContent>
        </Empty>
    );
}