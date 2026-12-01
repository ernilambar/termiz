// Pure copy-mode state: movement, selection and prompt jumps. The component
// renders the result through the terminal selection API; nothing here touches
// the buffer.

export interface Point {
    x: number;
    y: number;
}

export interface CopyState {
    cursor: Point;
    // anchor is set once a visual selection starts.
    anchor: Point | null;
    lineMode: boolean;
}

export interface CopyEnv {
    cols: number;
    rows: number;
    firstLine: number;
    lastLine: number;
    lineText: (y: number) => string;
    markLines: number[];
}

export type CopyAction =
    | 'left'
    | 'right'
    | 'up'
    | 'down'
    | 'word-fwd'
    | 'word-back'
    | 'line-start'
    | 'line-end'
    | 'top'
    | 'bottom'
    | 'half-page-up'
    | 'half-page-down'
    | 'page-up'
    | 'page-down'
    | 'select-char'
    | 'select-line'
    | 'prev-mark'
    | 'next-mark';

export function startCopy(y: number, x: number, env: CopyEnv): CopyState {
    return {cursor: clampPoint({x, y}, env), anchor: null, lineMode: false};
}

export function reduceCopy(state: CopyState, action: CopyAction, env: CopyEnv): CopyState {
    const {cursor} = state;
    const halfPage = Math.max(1, Math.floor(env.rows / 2));

    switch (action) {
        case 'left':
            return move(state, env, left(cursor, env));
        case 'right':
            return move(state, env, right(cursor, env));
        case 'up':
            return move(state, env, vertical(cursor, -1));
        case 'down':
            return move(state, env, vertical(cursor, 1));
        case 'word-fwd':
            return move(state, env, wordForward(cursor, env));
        case 'word-back':
            return move(state, env, wordBack(cursor, env));
        case 'line-start':
            return move(state, env, {x: 0, y: cursor.y});
        case 'line-end':
            return move(state, env, {x: endOfLine(cursor.y, env), y: cursor.y});
        case 'top':
            return move(state, env, {x: cursor.x, y: env.firstLine});
        case 'bottom':
            return move(state, env, {x: cursor.x, y: env.lastLine});
        case 'half-page-up':
            return move(state, env, vertical(cursor, -halfPage));
        case 'half-page-down':
            return move(state, env, vertical(cursor, halfPage));
        case 'page-up':
            return move(state, env, vertical(cursor, -env.rows));
        case 'page-down':
            return move(state, env, vertical(cursor, env.rows));
        case 'select-char':
            return {
                cursor,
                anchor: state.anchor ? null : cursor,
                lineMode: false,
            };
        case 'select-line':
            return state.lineMode && state.anchor
                ? {cursor, anchor: null, lineMode: false}
                : {cursor, anchor: cursor, lineMode: true};
        case 'prev-mark':
            return move(state, env, previousMark(cursor, env));
        case 'next-mark':
            return move(state, env, nextMark(cursor, env));
        default:
            return state;
    }
}

// selectionRange returns the inclusive range to show, or null for a bare
// cursor with no visual selection.
export function selectionRange(state: CopyState): {start: Point; end: Point} | null {
    if (!state.anchor) {
        return null;
    }
    const a = state.anchor;
    const b = state.cursor;
    const start = a.y < b.y || (a.y === b.y && a.x <= b.x) ? a : b;
    const end = start === a ? b : a;
    return {start, end};
}

export function clampPoint(point: Point, env: CopyEnv): Point {
    const y = Math.min(env.lastLine, Math.max(env.firstLine, point.y));
    const maxX = endOfLine(y, env);
    const x = Math.min(maxX, Math.max(0, point.x));
    return {x, y};
}

function move(state: CopyState, env: CopyEnv, point: Point): CopyState {
    return {...state, cursor: clampPoint(point, env)};
}

function endOfLine(y: number, env: CopyEnv): number {
    const length = env.lineText(y).length;
    if (length <= 0) {
        return 0;
    }
    return Math.max(0, Math.min(env.cols - 1, length - 1));
}

function lineEndExclusive(y: number, env: CopyEnv): number {
    return endOfLine(y, env);
}

function left(point: Point, env: CopyEnv): Point {
    if (point.x > 0) {
        return {x: point.x - 1, y: point.y};
    }
    if (point.y > env.firstLine) {
        return {x: endOfLine(point.y - 1, env), y: point.y - 1};
    }
    return point;
}

function right(point: Point, env: CopyEnv): Point {
    const last = lineEndExclusive(point.y, env);
    if (point.x < last) {
        return {x: point.x + 1, y: point.y};
    }
    if (point.y < env.lastLine) {
        return {x: 0, y: point.y + 1};
    }
    return point;
}

function vertical(point: Point, delta: number): Point {
    return {x: point.x, y: point.y + delta};
}

function wordForward(point: Point, env: CopyEnv): Point {
    const line = env.lineText(point.y);
    const next = nextWordStart(line, point.x);
    if (next !== null) {
        return {x: next, y: point.y};
    }
    for (let y = point.y + 1; y <= env.lastLine; y++) {
        const match = nextWordStart(env.lineText(y), -1);
        if (match !== null) {
            return {x: match, y};
        }
    }
    return {x: endOfLine(env.lastLine, env), y: env.lastLine};
}

function wordBack(point: Point, env: CopyEnv): Point {
    const line = env.lineText(point.y);
    const previous = previousWordStart(line, point.x);
    if (previous !== null) {
        return {x: previous, y: point.y};
    }
    for (let y = point.y - 1; y >= env.firstLine; y--) {
        const text = env.lineText(y);
        const match = previousWordStart(text, text.length);
        if (match !== null) {
            return {x: match, y};
        }
    }
    return {x: 0, y: env.firstLine};
}

// nextWordStart finds the first word beginning after x, or null.
export function nextWordStart(line: string, x: number): number | null {
    for (const match of line.matchAll(/[A-Za-z0-9_]+/g)) {
        if (match.index !== undefined && match.index > x) {
            return match.index;
        }
    }
    return null;
}

// previousWordStart finds the last word beginning at or before x, or null.
export function previousWordStart(line: string, x: number): number | null {
    let found: number | null = null;
    for (const match of line.matchAll(/[A-Za-z0-9_]+/g)) {
        if (match.index !== undefined && match.index < x) {
            found = match.index;
        }
    }
    return found;
}

function previousMark(point: Point, env: CopyEnv): Point {
    const candidates = env.markLines.filter((line) => line < point.y).sort((a, b) => b - a);
    return candidates.length > 0 ? {x: 0, y: candidates[0]} : point;
}

function nextMark(point: Point, env: CopyEnv): Point {
    const candidates = env.markLines.filter((line) => line > point.y).sort((a, b) => a - b);
    return candidates.length > 0 ? {x: 0, y: candidates[0]} : point;
}
