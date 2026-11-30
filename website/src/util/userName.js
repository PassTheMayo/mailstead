// userName is how an administrator is named: their first and last name, or their username until they have one
export default function userName(user) {
    if (!user) return '';

    return [user.first_name, user.last_name].filter(Boolean).join(' ') || user.username;
}