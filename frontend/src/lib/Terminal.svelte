<script lang="ts">
    import {onMount} from 'svelte';
    import {FitAddon} from '@xterm/addon-fit';
    import {Terminal, type ITerminalOptions, type ITheme} from '@xterm/xterm';
    import '@xterm/xterm/css/xterm.css';
    import {app} from '../../wailsjs/go/models';
    import {ReportWorkingDir, ResizeTerminal, SetWindowTitle, StartTerminal, StopTerminal, WriteTerminal} from '../../wailsjs/go/app/App';
    import {EventsOff, EventsOn} from '../../wailsjs/runtime/runtime';

    const outputEvent = 'terminal:output';
    const exitEvent = 'terminal:exit';
    // xterm.js defaults to 1000 rows; the config's 0 means "library default".
    const libraryScrollback = 1000;
    const fontFallbacks = 'Menlo, Monaco, "SF Mono", "SFMono-Regular", Consolas, "Liberation Mono", monospace';
    // DECSCUSR 0 clears a program's cursor override, so the configured shape
    // applies again when the cursor lock is on.
    const resetCursorStyle = '\x1b[0 q';

    let {
        settings = null,
        changed = null,
    }: {
        settings?: app.TerminalSettings | null;
        changed?: string[] | null;
    } = $props();

    let host: HTMLDivElement | undefined = $state();
    let term: Terminal | undefined;
    let fit: FitAddon | undefined;

    function wants(keys: string[] | null, key: string): boolean {
        return keys === null || keys.includes(key);
    }

    function wantsPrefix(keys: string[] | null, prefix: string): boolean {
        return keys === null || keys.some((key) => key.startsWith(prefix));
    }

    function fontFamily(family: string | undefined): string {
        const name = (family ?? '').trim();
        if (!name) {
            return fontFallbacks;
        }
        if (/^(monospace|sans-serif|serif|ui-monospace)$/i.test(name) || /^".*"$|^'.*'$/.test(name)) {
            return `${name}, ${fontFallbacks}`;
        }
        return `"${name.replaceAll('"', '')}", ${fontFallbacks}`;
    }

    function scrollback(rows: number): number {
        if (rows < 0) {
            return 0;
        }
        if (rows === 0) {
            return libraryScrollback;
        }
        return rows;
    }

    function cursorStyle(style: string | undefined): 'block' | 'underline' | 'bar' {
        switch (style) {
            case 'underline':
            case 'bar':
                return style;
            default:
                return 'block';
        }
    }

    function terminalTheme(theme: app.ThemeView): ITheme {
        const ansi = theme.ansi ?? [];
        return {
            background: theme.background,
            foreground: theme.foreground,
            cursor: theme.cursor,
            cursorAccent: theme.cursorAccent,
            selectionBackground: theme.selectionBackground,
            selectionForeground: theme.selectionForeground,
            black: ansi[0],
            red: ansi[1],
            green: ansi[2],
            yellow: ansi[3],
            blue: ansi[4],
            magenta: ansi[5],
            cyan: ansi[6],
            white: ansi[7],
            brightBlack: ansi[8],
            brightRed: ansi[9],
            brightGreen: ansi[10],
            brightYellow: ansi[11],
            brightBlue: ansi[12],
            brightMagenta: ansi[13],
            brightCyan: ansi[14],
            brightWhite: ansi[15],
        };
    }

    function terminalOptions(current: app.TerminalSettings | null): ITerminalOptions {
        const options: ITerminalOptions = {
            allowProposedApi: true,
            cursorBlink: true,
        };
        if (current) {
            options.fontFamily = fontFamily(current.fontFamily);
            options.fontSize = current.fontSize;
            options.lineHeight = current.lineHeight;
            options.scrollback = scrollback(current.scrollback);
            options.cursorStyle = cursorStyle(current.cursorStyle);
            options.cursorBlink = current.cursorBlink;
            options.theme = terminalTheme(current.theme);
        }
        return options;
    }

    // applySettings applies only the keys a reload reported (or everything when
    // keys is null), so unrelated runtime state such as a font zoom survives.
    function applySettings(target: Terminal, current: app.TerminalSettings, keys: string[] | null) {
        const fontChanged = wantsPrefix(keys, 'font.');
        if (fontChanged) {
            target.options.fontFamily = fontFamily(current.fontFamily);
            target.options.fontSize = current.fontSize;
            target.options.lineHeight = current.lineHeight;
        }

        if (wants(keys, 'terminal.scrollback_rows')) {
            target.options.scrollback = scrollback(current.scrollback);
        }

        if (wantsPrefix(keys, 'terminal.cursor_')) {
            target.options.cursorStyle = cursorStyle(current.cursorStyle);
            target.options.cursorBlink = current.cursorBlink;
            if (current.cursorLock) {
                target.write(resetCursorStyle);
            }
        }

        if (wants(keys, 'theme.name')) {
            target.options.theme = terminalTheme(current.theme);
        }

        if (fontChanged) {
            fit?.fit();
            ResizeTerminal(target.cols, target.rows).catch(console.error);
        }
    }

    $effect(() => {
        const current = settings;
        const keys = changed;
        if (!term || !current) {
            return;
        }
        applySettings(term, current, keys);
    });

    onMount(() => {
        if (!host) {
            return;
        }

        term = new Terminal(terminalOptions(settings));
        fit = new FitAddon();
        term.loadAddon(fit);

        term.open(host);
        fit.fit();

        const output = (payload: unknown) => {
            if (typeof payload !== 'string') {
                return;
            }
            term!.write(Uint8Array.from(atob(payload), (char) => char.charCodeAt(0)));
        };

        EventsOn(outputEvent, output);
        EventsOn(exitEvent, () => term!.write('\r\n[process exited]\r\n'));

        const observer = new ResizeObserver(() => {
            fit!.fit();
            ResizeTerminal(term!.cols, term!.rows).catch(console.error);
        });
        observer.observe(host);

        const input = term.onData((data) => {
            WriteTerminal(data).catch(console.error);
        });

        const title = term.onTitleChange((value) => {
            SetWindowTitle(value).catch(console.error);
        });

        const workingDir = term.parser.registerOscHandler(7, (data) => {
            ReportWorkingDir(data).catch(console.error);
            return true;
        });

        StartTerminal(term.cols, term.rows).catch((error) => {
            term!.write(`\r\nFailed to start shell: ${String(error)}\r\n`);
        });

        term.focus();

        return () => {
            input.dispose();
            title.dispose();
            workingDir.dispose();
            observer.disconnect();
            EventsOff(outputEvent);
            EventsOff(exitEvent);
            term!.dispose();
            term = undefined;
            fit = undefined;
            StopTerminal().catch(console.error);
        };
    });
</script>

<div class="terminal" bind:this={host}></div>

<style>
    .terminal {
        height: 100%;
    }
</style>
