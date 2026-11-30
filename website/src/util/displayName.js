// displayName is how a person is named in lists: their name, or else their address
export default function displayName(address) {
    if (!address) return 'Unknown sender';

    return address.name || address.address;
}