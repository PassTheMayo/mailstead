const alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789';

// generatePassword returns a random password of letters and digits that cannot be mistaken for each other
export default function generatePassword(length = 20) {
    const values = crypto.getRandomValues(new Uint32Array(length));

    return Array.from(values, (value) => alphabet[value % alphabet.length]).join('');
}