// initials are the letters shown in a person's avatar
export default function initials(value = '') {
    const words = value.replace(/@.*/, '').split(/[\s._-]+/).filter(Boolean);

    if (words.length < 1) return '?';
    if (words.length === 1) return words[0].slice(0, 2).toUpperCase();

    return (words[0][0] + words[words.length - 1][0]).toUpperCase();
}