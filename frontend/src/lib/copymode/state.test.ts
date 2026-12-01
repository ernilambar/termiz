import {describe, expect, it} from 'vitest';
import {nextWordStart, previousWordStart, reduceCopy, selectionRange, startCopy, type CopyEnv} from './state';

const lines = ['first line here', 'second  line', '', 'last line'];

const env: CopyEnv = {
    cols: 40,
    rows: 10,
    firstLine: 0,
    lastLine: lines.length - 1,
    lineText: (y) => lines[y] ?? '',
    markLines: [0, 2],
};

function copyAt(x: number, y: number) {
    return startCopy(y, x, env);
}

describe('startCopy', () => {
    it('clamps the starting point', () => {
        expect(copyAt(100, 0).cursor).toEqual({x: 14, y: 0});
        expect(startCopy(99, 0, env).cursor.y).toBe(3);
    });
});

describe('movement', () => {
    it('moves left and right with wrapping', () => {
        expect(reduceCopy(copyAt(0, 0), 'left', env).cursor).toEqual({x: 0, y: 0});
        expect(reduceCopy(copyAt(0, 3), 'left', env).cursor).toEqual({x: 0, y: 2});
        expect(reduceCopy(copyAt(0, 1), 'left', env).cursor).toEqual({x: 14, y: 0});
        expect(reduceCopy(copyAt(14, 0), 'right', env).cursor).toEqual({x: 0, y: 1});
        expect(reduceCopy(copyAt(0, 3), 'right', env).cursor).toEqual({x: 1, y: 3});
        expect(reduceCopy(copyAt(8, 3), 'right', env).cursor).toEqual({x: 8, y: 3});
    });

    it('keeps the column when moving vertically and clamps long lines', () => {
        expect(reduceCopy(copyAt(5, 0), 'down', env).cursor).toEqual({x: 5, y: 1});
        expect(reduceCopy(copyAt(11, 1), 'up', env).cursor).toEqual({x: 11, y: 0});
        expect(reduceCopy(copyAt(12, 1), 'down', env).cursor).toEqual({x: 0, y: 2});
    });

    it('jumps to line start and end', () => {
        expect(reduceCopy(copyAt(5, 0), 'line-start', env).cursor).toEqual({x: 0, y: 0});
        expect(reduceCopy(copyAt(0, 1), 'line-end', env).cursor).toEqual({x: 11, y: 1});
    });

    it('jumps to top and bottom', () => {
        expect(reduceCopy(copyAt(0, 1), 'top', env).cursor.y).toBe(0);
        expect(reduceCopy(copyAt(0, 1), 'bottom', env).cursor.y).toBe(3);
    });

    it('moves by half pages and full pages', () => {
        expect(reduceCopy(copyAt(0, 2), 'half-page-up', env).cursor.y).toBe(0);
        expect(reduceCopy(copyAt(0, 0), 'half-page-down', env).cursor.y).toBe(3);
        expect(reduceCopy(copyAt(0, 3), 'page-up', env).cursor.y).toBe(0);
        expect(reduceCopy(copyAt(0, 0), 'page-down', env).cursor.y).toBe(3);
    });

    it('moves by words across lines', () => {
        expect(reduceCopy(copyAt(0, 0), 'word-fwd', env).cursor).toEqual({x: 6, y: 0});
        expect(reduceCopy(copyAt(13, 0), 'word-fwd', env).cursor).toEqual({x: 0, y: 1});
        expect(reduceCopy(copyAt(8, 1), 'word-back', env).cursor).toEqual({x: 0, y: 1});
        expect(reduceCopy(copyAt(0, 1), 'word-back', env).cursor).toEqual({x: 11, y: 0});
    });

    it('walks prompt marks', () => {
        expect(reduceCopy(copyAt(4, 3), 'prev-mark', env).cursor.y).toBe(2);
        expect(reduceCopy(copyAt(0, 0), 'next-mark', env).cursor.y).toBe(2);
    });
});

describe('selection', () => {
    it('keeps a bare cursor without an anchor', () => {
        expect(selectionRange(copyAt(0, 0))).toBeNull();
    });

    it('toggles char selection and normalises the range', () => {
        const selected = reduceCopy(copyAt(5, 0), 'select-char', env);
        expect(selected.anchor).toEqual({x: 5, y: 0});

        const moved = reduceCopy(selected, 'down', env);
        const range = selectionRange(moved);
        expect(range).toEqual({start: {x: 5, y: 0}, end: {x: 5, y: 1}});

        expect(reduceCopy(selected, 'select-char', env).anchor).toBeNull();
    });

    it('marks line selection mode', () => {
        const state = reduceCopy(copyAt(3, 1), 'select-line', env);
        expect(state.lineMode).toBe(true);
        expect(state.anchor).toEqual({x: 3, y: 1});
    });
});

describe('word scanning', () => {
    it('finds the next and previous word', () => {
        expect(nextWordStart('foo bar baz', 0)).toBe(4);
        expect(nextWordStart('foo bar baz', 10)).toBeNull();
        expect(previousWordStart('foo bar baz', 10)).toBe(8);
        expect(previousWordStart('foo bar baz', 0)).toBeNull();
    });
});
