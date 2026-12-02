// splitAddresses splits a list of email or IP addresses, or domain names, separated by new lines, commas, semicolons or
// spaces
export default function splitAddresses(value = '') {
    return value.split(/[\s,;]+/).filter(Boolean);
}