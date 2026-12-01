import type {Terminal} from '@xterm/xterm';
import {selectionRange, type CopyEnv, type CopyState, type Point} from '../copymode/state';
import {selectRange} from './navigation';

// Small wrappers around xterm buffer access so components do not repeat the
// scrollback and selection maths.

export function lineText(term: Terminal | undefined, y: number): string {
    return term?.buffer.active.getLine(y)?.translateToString(true) ?? '';
}

export function bufferEnv(term: Terminal, markLines: number[]): CopyEnv {
    return {
        cols: term.cols,
        rows: term.rows,
        firstLine: 0,
        lastLine: Math.max(0, term.buffer.active.length - 1),
        lineText: (y) => lineText(term, y),
        markLines,
    };
}

// ensureVisible scrolls the viewport just enough to show y.
export function ensureVisible(term: Terminal, y: number): void {
    const top = term.buffer.active.baseY;
    if (y < top) {
        term.scrollToLine(y);
    } else if (y >= top + term.rows) {
        term.scrollToLine(y - term.rows + 1);
    }
}

// renderCopySelection shows the copy-mode cursor as a one-cell selection, or
// the visual range when an anchor is set. It returns the local cell count.
export function renderCopySelection(term: Terminal, state: CopyState): number {
    const range = selectionRange(state);
    if (!range) {
        term.select(state.cursor.x, state.cursor.y, 1);
        ensureVisible(term, state.cursor.y);
        return 1;
    }

    const length = cellDistance(range.start, range.end, term.cols) + 1;
    term.select(range.start.x, range.start.y, length);
    ensureVisible(term, state.cursor.y);
    return length;
}

// cellDistance is the number of cells between two buffer points.
export function cellDistance(start: Point, end: Point, cols: number): number {
    return (end.y - start.y) * cols + (end.x - start.x);
}

// selectLines highlights a whole-line span.
export function selectLines(term: Terminal, span: {start: number; end: number}): void {
    const selection = selectRange(span, term.cols);
    term.select(selection.x, selection.y, selection.length);
}

// selectionLength restores a saved xterm selection range.
export function selectionLength(
    range: {start: Point; end: Point},
    cols: number,
): {x: number; y: number; length: number} {
    return {
        x: range.start.x,
        y: range.start.y,
        length: cellDistance(range.start, range.end, cols) + 1,
    };
}
