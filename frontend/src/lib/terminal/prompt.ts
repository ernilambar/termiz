import type {Terminal} from '@xterm/xterm';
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

// Prompt and failure navigation: pure choice in navigation.ts, terminal
// scrolling and selection here.

export function scrollToLine(terminal: Terminal, line: number): void {
    terminal.scrollToLine(Math.max(0, line - 2));
}

export function jumpToPreviousPrompt(terminal: Terminal, marks: MarkInfo[]): MarkInfo | null {
    const mark = previousPrompt(marks, terminal.buffer.active.baseY);
    if (mark) {
        scrollToLine(terminal, mark.promptLine);
    }
    return mark;
}

export function jumpToNextPrompt(terminal: Terminal, marks: MarkInfo[]): MarkInfo | null {
    const mark = nextPrompt(marks, terminal.buffer.active.baseY + 1);
    if (mark) {
        scrollToLine(terminal, mark.promptLine);
    }
    return mark;
}

export function jumpToFailureAbove(terminal: Terminal, marks: MarkInfo[]): MarkInfo | null {
    const mark = previousFailure(marks, terminal.buffer.active.baseY + terminal.rows - 1);
    if (mark) {
        scrollToLine(terminal, mark.promptLine);
    }
    return mark;
}

export function jumpToFailureBelow(terminal: Terminal, marks: MarkInfo[], fromLine: number): MarkInfo | null {
    const mark = nextFailure(marks, fromLine);
    if (mark) {
        scrollToLine(terminal, mark.promptLine);
    }
    return mark;
}

// failedCommandText is what the failure box shows and copies.
export function failedCommandText(terminal: Terminal, mark: MarkInfo): string {
    return textForLines(commandLines(mark), (y) => terminal.buffer.active.getLine(y)?.translateToString(true) ?? '');
}

// selectLastOutput highlights the most recent command's output.
export function selectLastOutput(terminal: Terminal, marks: MarkInfo[]): boolean {
    const mark = marks.at(-1);
    const span = mark ? outputLines(mark) : null;
    if (!span) {
        return false;
    }
    const selection = selectRange(span, terminal.cols);
    terminal.select(selection.x, selection.y, selection.length);
    scrollToLine(terminal, span.start);
    return true;
}
