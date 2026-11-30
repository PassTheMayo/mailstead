import { useRouter, useSearchParams } from 'next/navigation';

// useMailParams reads which mailbox, folder and message webmail shows from the URL, and changes them
export default function useMailParams() {
    const router = useRouter();
    const searchParams = useSearchParams();

    const navigate = (changes, { replace = false } = {}) => {
        const next = new URLSearchParams(searchParams);

        for (const [key, value] of Object.entries(changes)) {
            if (value) next.set(key, value);
            else next.delete(key);
        }

        const url = `/mail?${next.toString()}`;

        if (replace) router.replace(url);
        else router.push(url);
    };

    return {
        mailboxID: searchParams.get('mailbox'),
        folderID: searchParams.get('folder'),
        messageID: searchParams.get('message'),
        navigate
    };
}