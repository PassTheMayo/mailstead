// splitLines splits text written one entry per line, such as words to look for, trimming each and leaving out blank
// lines
export default function splitLines(value = '') {
    return value.split('\n').map((line) => line.trim()).filter(Boolean);
}