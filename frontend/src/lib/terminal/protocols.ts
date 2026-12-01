import type {IDisposable, IMarker, Terminal} from '@xterm/xterm';

// Progress reported by OSC 9;4. state follows the protocol: 0 hidden, 1
// normal, 2 error, 3 indeterminate, 4 warning.
export interface Progress {
    state: number;
    value: number;
}

// A command as delimited by OSC 133 semantic prompts.
export interface CommandMark {
    prompt: IMarker;
    command?: IMarker;
    output?: IMarker;
    finished?: IMarker;
    exitCode?: number;
    startedAt?: number;
    durationMs?: number;
}

export interface ProtocolCallbacks {
    notify: (title: string, body: string) => void;
    saveDownload: (name: string, data: string) => void;
    clipboard: (text: string) => void;
    onProgress: (progress: Progress | null) => void;
    onCursor: (cursor: string) => void;
}

export interface ProtocolHandle {
    marks: CommandMark[];
    dispose: () => void;
}

const maxClipboardBytes = 128 * 1024;
// xterm drops any OSC sequence longer than this many characters before a
// handler sees it (PAYLOAD_LIMIT), so it bounds a transfer's base64 payload.
const maxDownloadChars = 10_000_000;
const maxMarks = 200;
// A command that ran this long while the window was in the background gets a
// notification when it finishes.
const longCommandMs = 10_000;

const pointerShapes: Record<string, string> = {
    default: 'default',
    text: 'text',
    pointer: 'pointer',
    crosshair: 'crosshair',
    move: 'move',
    'ew-resize': 'ew-resize',
    'ns-resize': 'ns-resize',
    'nwse-resize': 'nwse-resize',
    'nesw-resize': 'nesw-resize',
    'col-resize': 'col-resize',
    'row-resize': 'row-resize',
    wait: 'wait',
    progress: 'progress',
    'not-allowed': 'not-allowed',
    grab: 'grab',
    grabbing: 'grabbing',
    'zoom-in': 'zoom-in',
    'zoom-out': 'zoom-out',
    help: 'help',
    'context-menu': 'context-menu',
    cell: 'cell',
    'vertical-text': 'vertical-text',
    alias: 'alias',
    copy: 'copy',
    'no-drop': 'no-drop',
    'all-scroll': 'all-scroll',
};

// registerProtocols wires the OSC handlers the terminal library does not
// implement itself. OSC 7 (working directory) stays in the component because
// it feeds the Go session state.
export function registerProtocols(terminal: Terminal, callbacks: ProtocolCallbacks): ProtocolHandle {
    const marks: CommandMark[] = [];
    const disposables: IDisposable[] = [];

    const on = (ident: number, handler: (data: string) => boolean) => {
        disposables.push(terminal.parser.registerOscHandler(ident, handler));
    };

    on(9, (data) => {
        if (data.startsWith('4;')) {
            callbacks.onProgress(parseProgress(data));
            return true;
        }
        if (data.trim()) {
            callbacks.notify('', data.trim());
        }
        return true;
    });

    on(22, (data) => {
        callbacks.onCursor(pointerShapes[data.trim()] ?? 'default');
        return true;
    });

    on(52, (data) => {
        handleClipboard(data, callbacks);
        return true;
    });

    on(133, (data) => {
        handleSemanticPrompt(terminal, marks, data, callbacks);
        return true;
    });

    on(777, (data) => {
        const [kind, title, body] = splitN(data, ';', 3);
        if (kind === 'notify' && (title || body)) {
            callbacks.notify(title ?? '', body ?? '');
        }
        return true;
    });

    // Returning false passes inline images and other 1337 commands on to the
    // image addon, whose handler was registered earlier and runs after this one.
    on(1337, (data) => handleFileTransfer(data, callbacks));

    return {
        marks,
        dispose: () => {
            for (const disposable of disposables) {
                disposable.dispose();
            }
            for (const mark of marks) {
                disposeMark(mark);
            }
            marks.length = 0;
        },
    };
}

// disposeMark releases every marker a command registered.
function disposeMark(mark: CommandMark): void {
    mark.prompt.dispose();
    mark.command?.dispose();
    mark.output?.dispose();
    mark.finished?.dispose();
}

function parseProgress(data: string): Progress | null {
    // data is "4;state;value" (the leading OSC 9 is already consumed).
    const [, stateText, valueText] = splitN(data, ';', 3);
    const state = Number(stateText);
    if (!Number.isFinite(state) || state === 0) {
        return null;
    }
    const value = Number(valueText);
    return {
        state,
        value: Number.isFinite(value) ? value : -1,
    };
}

function handleClipboard(data: string, callbacks: ProtocolCallbacks): void {
    const separator = data.indexOf(';');
    if (separator < 0) {
        return;
    }
    const selection = data.slice(0, separator);
    const encoded = data.slice(separator + 1);
    if (!encoded || encoded === '?' || encoded.length > maxClipboardBytes) {
        return;
    }
    if (selection && !selection.split(';').some((s) => s === 'c' || s === 'p')) {
        return;
    }
    const text = decodeBase64(encoded);
    if (text !== null && text !== '') {
        callbacks.clipboard(text);
    }
}

function handleSemanticPrompt(
    terminal: Terminal,
    marks: CommandMark[],
    data: string,
    callbacks: ProtocolCallbacks,
): void {
    const [kind, exitCode] = splitN(data, ';', 2);
    if (kind === 'A') {
        const marker = terminal.registerMarker(0);
        if (marker) {
            marks.push({prompt: marker});
            while (marks.length > maxMarks) {
                const removed = marks.shift();
                if (removed) {
                    disposeMark(removed);
                }
            }
        }
        return;
    }

    const current = marks.at(-1);
    if (!current) {
        return;
    }

    switch (kind) {
        case 'B':
            current.command = terminal.registerMarker(0);
            break;
        case 'C':
            current.output = terminal.registerMarker(0);
            current.startedAt = Date.now();
            break;
        case 'D': {
            current.finished = terminal.registerMarker(0);
            const finishedAt = Date.now();
            current.exitCode = Number.isFinite(Number(exitCode)) ? Number(exitCode) : undefined;
            if (current.startedAt) {
                current.durationMs = finishedAt - current.startedAt;
            }
            if (current.durationMs && current.durationMs >= longCommandMs && !document.hasFocus()) {
                const seconds = Math.round(current.durationMs / 1000);
                callbacks.notify('Command finished', `Finished in ${seconds}s`);
            }
            break;
        }
    }
}

// handleFileTransfer saves OSC 1337 file transfers and reports whether it
// consumed the sequence.
function handleFileTransfer(data: string, callbacks: ProtocolCallbacks): boolean {
    if (!data.startsWith('File=')) {
        return false;
    }
    const colon = data.indexOf(':');
    if (colon < 0) {
        return false;
    }

    const header = data.slice('File='.length, colon);
    const params = new Map<string, string>();
    for (const part of header.split(';')) {
        const separator = part.indexOf('=');
        if (separator > 0) {
            params.set(part.slice(0, separator), part.slice(separator + 1));
        }
    }

    // Inline images are rendered by the image addon; only transfers are saved.
    if (params.get('inline') === '1') {
        return false;
    }

    const payload = data.slice(colon + 1).replace(/\s+/g, '');
    if (!payload || payload.length > maxDownloadChars) {
        return true;
    }

    const encodedName = params.get('name');
    const name = encodedName ? decodeBase64(encodedName) : null;
    if (!name) {
        return true;
    }
    callbacks.saveDownload(name, payload);
    return true;
}

function decodeBase64(encoded: string): string | null {
    try {
        const binary = atob(encoded);
        const bytes = Uint8Array.from(binary, (char) => char.charCodeAt(0));
        return new TextDecoder('utf-8').decode(bytes);
    } catch {
        return null;
    }
}

function splitN(value: string, separator: string, limit: number): string[] {
    const parts = value.split(separator);
    if (parts.length <= limit) {
        return parts;
    }
    return [...parts.slice(0, limit - 1), parts.slice(limit - 1).join(separator)];
}
