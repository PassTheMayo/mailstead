// formatAddress shows an email address with its name, as people type it: Jane Doe <jane@example.com>
export default function formatAddress(address) {
    if (!address) return '';

    return address.name ? `${address.name} <${address.address}>` : address.address;
}