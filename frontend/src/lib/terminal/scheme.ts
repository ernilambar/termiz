import type {IDisposable, Terminal} from '@xterm/xterm';

// DEC mode 2031 asks the terminal to report its color scheme whenever it
// changes: CSI ? 997 ; 1 n for dark and CSI ? 997 ; 2 n for light. Programs
// probe the mode with DECRQM and read the current scheme with CSI ? 996 n.
// xterm.js implements none of this, so programs that adapt their palette to
// the terminal need this shim. The colors themselves come from the OSC 10/11
// replies xterm.js already sends.
const colorSchemeMode = 2031;
const colorSchemeQuery = 996;

export interface ColorSchemeHandle {
    // report tells a listening program the theme's light/dark character.
    report: (light: boolean) => void;
    dispose: () => void;
}

function selectsMode(params: (number | number[])[]): boolean {
    return params.some((param) => (Array.isArray(param) ? param[0] : param) === colorSchemeMode);
}

export function registerColorScheme(term: Terminal): ColorSchemeHandle {
    let light = false;
    let enabled = false;

    function send() {
        term.input(`\x1b[?997;${light ? 2 : 1}n`, false);
    }

    const onSet: IDisposable = term.parser.registerCsiHandler({prefix: '?', final: 'h'}, (params) => {
        if (selectsMode(params)) {
            enabled = true;
        }
        // Modes bundled in the same sequence still belong to xterm.
        return false;
    });
    const onReset: IDisposable = term.parser.registerCsiHandler({prefix: '?', final: 'l'}, (params) => {
        if (selectsMode(params)) {
            enabled = false;
        }
        return false;
    });
    const onRequest: IDisposable = term.parser.registerCsiHandler(
        {prefix: '?', intermediates: '$', final: 'p'},
        (params) => {
            if (params[0] !== colorSchemeMode) {
                return false;
            }
            // DECRPM: 1 is set, 2 is reset.
            term.input(`\x1b[?${colorSchemeMode};${enabled ? 1 : 2}$y`, false);
            return true;
        },
    );
    const onQuery: IDisposable = term.parser.registerCsiHandler({prefix: '?', final: 'n'}, (params) => {
        if (params[0] !== colorSchemeQuery) {
            return false;
        }
        send();
        return true;
    });

    return {
        report(next: boolean) {
            if (next === light) {
                return;
            }
            light = next;
            if (enabled) {
                send();
            }
        },
        dispose() {
            onSet.dispose();
            onReset.dispose();
            onRequest.dispose();
            onQuery.dispose();
        },
    };
}
