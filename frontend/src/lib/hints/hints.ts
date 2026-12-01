// Hints scan visible text for URLs and paths and label each match with a
// short keyboard code. Positions are zero-based cells within the viewport
// lines they were scanned from.

export interface Hint {
    text: string;
    x: number;
    y: number;
}

export interface ScannedLine {
    y: number;
    text: string;
}

const urlPattern = /\b(?:https?:\/\/|ftp:\/\/)[^\s<>"'`]+/g;
const pathPattern = /(?:^|[\s("'`])((?:~|\.{1,2})?\/[^\s"'`()<>]+)/g;
const trailingPunctuation = /[.,:;!?)\]}>]+$/;

export const defaultPatterns: RegExp[] = [urlPattern, pathPattern];

// findHints returns every distinct match on the given lines, in screen order.
export function findHints(lines: ScannedLine[], patterns: RegExp[] = defaultPatterns): Hint[] {
    const seen = new Set<string>();
    const hints: Hint[] = [];

    for (const line of lines) {
        for (const pattern of patterns) {
            pattern.lastIndex = 0;
            for (const match of line.text.matchAll(pattern)) {
                const raw = match[0];
                if (match.index === undefined) {
                    continue;
                }
                const text = raw.trim().replace(trailingPunctuation, '');
                if (!text) {
                    continue;
                }
                const x = match.index + raw.length - raw.trimStart().length;
                const key = `${line.y}:${x}:${text}`;
                if (seen.has(key)) {
                    continue;
                }
                seen.add(key);
                hints.push({text, x, y: line.y});
            }
        }
    }

    return hints;
}

// labelsFor returns a, b, … z, aa, ab, … for the requested count.
export function labelsFor(count: number): string[] {
    const labels: string[] = [];
    for (let i = 0; i < count; i++) {
        labels.push(labelFor(i));
    }
    return labels;
}

function labelFor(index: number): string {
    let value = index + 1;
    let label = '';
    while (value > 0) {
        value--;
        label = String.fromCharCode(97 + (value % 26)) + label;
        value = Math.floor(value / 26);
    }
    return label;
}

// resolveLabel returns the index of the label exactly matching typed.
export function resolveLabel(labels: string[], typed: string): number | null {
    const index = labels.indexOf(typed);
    return index === -1 ? null : index;
}

// isLabelPrefix reports whether typed can still become a label.
export function isLabelPrefix(labels: string[], typed: string): boolean {
    return labels.some((label) => label.startsWith(typed));
}
