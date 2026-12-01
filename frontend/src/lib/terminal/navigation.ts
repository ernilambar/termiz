// Pure navigation over OSC 133 command marks: prompt jumps, failure jumps and
// the range a failed command or its output covers.

export interface MarkInfo {
    promptLine: number;
    commandLine?: number;
    outputLine?: number;
    endLine?: number;
    exitCode?: number;
}

// previousPrompt returns the closest prompt above line.
export function previousPrompt(marks: MarkInfo[], line: number): MarkInfo | null {
    let best: MarkInfo | null = null;
    for (const mark of marks) {
        if (mark.promptLine < line && (!best || mark.promptLine > best.promptLine)) {
            best = mark;
        }
    }
    return best;
}

// nextPrompt returns the closest prompt at or below line.
export function nextPrompt(marks: MarkInfo[], line: number): MarkInfo | null {
    let best: MarkInfo | null = null;
    for (const mark of marks) {
        if (mark.promptLine >= line && (!best || mark.promptLine < best.promptLine)) {
            best = mark;
        }
    }
    return best;
}

// previousFailure returns the most recent failed command at or above line
// (inclusive), which is what "jump to the last failure" needs.
export function previousFailure(marks: MarkInfo[], line: number): MarkInfo | null {
    let best: MarkInfo | null = null;
    for (const mark of marks) {
        if (!isFailure(mark) || mark.promptLine > line) {
            continue;
        }
        if (!best || mark.promptLine > best.promptLine) {
            best = mark;
        }
    }
    return best;
}

// nextFailure returns the oldest failed command below line.
export function nextFailure(marks: MarkInfo[], line: number): MarkInfo | null {
    let best: MarkInfo | null = null;
    for (const mark of marks) {
        if (!isFailure(mark) || mark.promptLine <= line) {
            continue;
        }
        if (!best || mark.promptLine < best.promptLine) {
            best = mark;
        }
    }
    return best;
}

export function isFailure(mark: MarkInfo): boolean {
    return typeof mark.exitCode === 'number' && mark.exitCode !== 0;
}

// commandLines returns the inclusive line span holding the prompt and command.
export function commandLines(mark: MarkInfo): {start: number; end: number} {
    return {
        start: mark.promptLine,
        end: mark.commandLine ?? mark.promptLine,
    };
}

// outputLines returns the inclusive span of the command's output, if OSC 133
// reported both ends.
export function outputLines(mark: MarkInfo): {start: number; end: number} | null {
    if (mark.outputLine === undefined || mark.endLine === undefined) {
        return null;
    }
    return {start: mark.outputLine, end: Math.max(mark.outputLine, mark.endLine)};
}

// selectRange turns a line span into arguments for Terminal.select: a column,
// a row and a cell count, so the whole span is highlighted.
export function selectRange(span: {start: number; end: number}, cols: number): {x: number; y: number; length: number} {
    const start = Math.min(span.start, span.end);
    const end = Math.max(span.start, span.end);
    return {
        x: 0,
        y: start,
        length: (end - start + 1) * cols,
    };
}

// textForLines joins the given line span, which is what copy-failure and the
// failure box show.
export function textForLines(span: {start: number; end: number}, lineText: (y: number) => string): string {
    const lines: string[] = [];
    for (let y = span.start; y <= span.end; y++) {
        lines.push(lineText(y).trimEnd());
    }
    return lines.join('\n').trim();
}
