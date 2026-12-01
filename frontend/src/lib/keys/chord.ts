// Chord normalisation shared with the Go binding parser. A chord is
// "modifier+modifier+key" in the order cmd, ctrl, alt, shift, then a
// lowercased key token ("cmd+shift+u", "alt+pageup", "cmd+=").

const namedKeys: Record<string, string> = {
    enter: 'enter',
    return: 'enter',
    escape: 'escape',
    esc: 'escape',
    tab: 'tab',
    backspace: 'backspace',
    back: 'backspace',
    delete: 'delete',
    del: 'delete',
    insert: 'insert',
    ins: 'insert',
    home: 'home',
    end: 'end',
    pageup: 'pageup',
    pgup: 'pageup',
    pagedown: 'pagedown',
    pgdn: 'pagedown',
    up: 'up',
    arrowup: 'up',
    down: 'down',
    arrowdown: 'down',
    left: 'left',
    arrowleft: 'left',
    right: 'right',
    arrowright: 'right',
    ' ': 'space',
    spacebar: 'space',
};

function isFunctionKey(key: string): boolean {
    const match = /^f(\d+)$/.exec(key);
    if (!match) {
        return false;
    }
    const number = Number(match[1]);
    return number >= 1 && number <= 25;
}

export function keyToken(key: string): string | null {
    if (key === ' ') {
        return 'space';
    }
    const lower = key.toLowerCase();
    const named = namedKeys[lower];
    if (named) {
        return named;
    }
    if (isFunctionKey(lower)) {
        return lower;
    }
    if ([...key].length === 1 && key > ' ' && key < '\x7f') {
        return lower;
    }
    return null;
}

// chordFromEvent mirrors the Go parser: modifier order is fixed so the two
// sides produce identical strings.
export function chordFromEvent(event: KeyboardEvent): string | null {
    if (event.isComposing) {
        return null;
    }
    const token = keyToken(event.key);
    if (!token) {
        return null;
    }

    const parts: string[] = [];
    if (event.metaKey) {
        parts.push('cmd');
    }
    if (event.ctrlKey) {
        parts.push('ctrl');
    }
    if (event.altKey) {
        parts.push('alt');
    }
    if (event.shiftKey) {
        parts.push('shift');
    }
    parts.push(token);
    return parts.join('+');
}
