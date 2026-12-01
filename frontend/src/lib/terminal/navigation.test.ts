import {describe, expect, it} from 'vitest';
import {
    commandLines,
    nextFailure,
    nextPrompt,
    outputLines,
    previousFailure,
    previousPrompt,
    selectRange,
    textForLines,
    type MarkInfo,
} from './navigation';

const marks: MarkInfo[] = [
    {promptLine: 1, commandLine: 1, outputLine: 2, endLine: 3, exitCode: 0},
    {promptLine: 5, commandLine: 5, outputLine: 6, endLine: 8, exitCode: 1},
    {promptLine: 10, commandLine: 10, outputLine: 11, endLine: 12, exitCode: 0},
    {promptLine: 15, commandLine: 15, outputLine: 16, endLine: 18, exitCode: 2},
];

describe('prompt jumps', () => {
    it('finds the closest prompt above and below', () => {
        expect(previousPrompt(marks, 12)?.promptLine).toBe(10);
        expect(previousPrompt(marks, 1)).toBeNull();
        expect(nextPrompt(marks, 12)?.promptLine).toBe(15);
        expect(nextPrompt(marks, 16)).toBeNull();
    });
});

describe('failure jumps', () => {
    it('finds failures only', () => {
        expect(previousFailure(marks, 12)?.promptLine).toBe(5);
        expect(nextFailure(marks, 12)?.promptLine).toBe(15);
        expect(previousFailure(marks, 4)).toBeNull();
        expect(nextFailure(marks, 15)).toBeNull();
    });
});

describe('ranges', () => {
    it('spans the command lines', () => {
        expect(commandLines(marks[1])).toEqual({start: 5, end: 5});
    });

    it('spans the output lines when both ends are known', () => {
        expect(outputLines(marks[1])).toEqual({start: 6, end: 8});
        expect(outputLines({promptLine: 1, commandLine: 1})).toBeNull();
    });

    it('turns a span into a selection', () => {
        expect(selectRange({start: 6, end: 8}, 80)).toEqual({x: 0, y: 6, length: 240});
        expect(selectRange({start: 8, end: 6}, 80)).toEqual({x: 0, y: 6, length: 240});
    });

    it('reads the lines for the failure box', () => {
        const lines = ['', '$ false', 'output', '', '$ echo ok'];
        expect(textForLines({start: 1, end: 2}, (y) => lines[y] ?? '')).toBe('$ false\noutput');
    });
});
