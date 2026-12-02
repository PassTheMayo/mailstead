import { ArchiveIcon, FilePenLineIcon, FolderIcon, InboxIcon, OctagonAlertIcon, SendIcon, Trash2Icon } from 'lucide-react';

const specialUses = {
    '\\Drafts': { label: 'Drafts', icon: FilePenLineIcon },
    '\\Sent': { label: 'Sent', icon: SendIcon },
    '\\Archive': { label: 'Archive', icon: ArchiveIcon },
    '\\Junk': { label: 'Junk', icon: OctagonAlertIcon },
    '\\Trash': { label: 'Trash', icon: Trash2Icon }
};

// folderMeta is how a folder is shown: its label, its path (the label after the folders it is in, as in Projects/2026,
// for lists that do not nest), icon and nesting depth
export default function folderMeta(folder) {
    if (folder.name === 'INBOX') return { label: 'Inbox', path: 'Inbox', icon: InboxIcon, depth: 0 };

    const parts = folder.name.split('/');

    return {
        label: specialUses[folder.special_use]?.label ?? parts[parts.length - 1],
        path: specialUses[folder.special_use]?.label ?? folder.name,
        icon: specialUses[folder.special_use]?.icon ?? FolderIcon,
        depth: parts.length - 1
    };
}