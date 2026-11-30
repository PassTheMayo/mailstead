import { ArchiveIcon, FilePenLineIcon, FolderIcon, InboxIcon, OctagonAlertIcon, SendIcon, Trash2Icon } from 'lucide-react';

const specialUses = {
    '\\Drafts': { label: 'Drafts', icon: FilePenLineIcon },
    '\\Sent': { label: 'Sent', icon: SendIcon },
    '\\Archive': { label: 'Archive', icon: ArchiveIcon },
    '\\Junk': { label: 'Junk', icon: OctagonAlertIcon },
    '\\Trash': { label: 'Trash', icon: Trash2Icon }
};

// folderMeta is how a folder is shown: its label, icon and nesting depth
export default function folderMeta(folder) {
    if (folder.name === 'INBOX') return { label: 'Inbox', icon: InboxIcon, depth: 0 };

    const parts = folder.name.split('/');

    return {
        label: specialUses[folder.special_use]?.label ?? parts[parts.length - 1],
        icon: specialUses[folder.special_use]?.icon ?? FolderIcon,
        depth: parts.length - 1
    };
}