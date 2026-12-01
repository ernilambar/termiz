<script lang="ts">
    import {onMount, tick} from 'svelte';
    import {FitAddon} from '@xterm/addon-fit';
    import {ImageAddon} from '@xterm/addon-image';
    import {SearchAddon} from '@xterm/addon-search';
    import {WebLinksAddon} from '@xterm/addon-web-links';
    import {Terminal, type ITerminalOptions, type ITheme} from '@xterm/xterm';
    import '@xterm/xterm/css/xterm.css';
    import {app} from '../../wailsjs/go/models';
    import {Notify, OSC52Clipboard, ReportWorkingDir, ResizeTerminal, SaveDownload, SetWindowTitle, StartTerminal, StopTerminal, TerminalOutputAck, WriteTerminal} from '../../wailsjs/go/app/App';
    import {BrowserOpenURL, EventsOff, EventsOn} from '../../wailsjs/runtime/runtime';
    import {chordFromEvent} from './keys/chord';
    import {indexBindings} from './keys/index';
    import {type ActionContext, runAction} from './terminal/actions';
    import {type Progress, registerProtocols} from './terminal/protocols';

    const outputEvent = 'terminal:output';
    const exitEvent = 'terminal:exit';
    // xterm.js defaults to 1000 rows; the config's 0 means "library default".
    const libraryScrollback = 1000;
    const fontFallbacks = 'Menlo, Monaco, "SF Mono", "SFMono-Regular", Consolas, "Liberation Mono", monospace';
    // DECSCUSR 0 clears a program's cursor override, so the configured shape
    // applies again when the cursor lock is on.
    const resetCursorStyle = '\x1b[0 q';
    const minFontSize = 6;
    const maxFontSize = 72;
    const zoomStep = 1.1;

    let {
        settings = null,
        changed = null,
    }: {
        settings?: app.TerminalSettings | null;
        changed?: string[] | null;
    } = $props();

    let host: HTMLDivElement | undefined = $state();
    let findInput: HTMLInputElement | undefined = $state();
    let term: Terminal | undefined;
    let fit: FitAddon | undefined;
    let search: SearchAddon | undefined;

    let findOpen = $state(false);
    let findTerm = $state('');
    let findRegex = $state(false);
    let progress = $state<Progress | null>(null);
    let cursorShape = $state('default');
    let protocols: {dispose: () => void} | undefined;

    let baseFontSize = 14;
    let zoom = 1;

    const indexes = $derived(indexBindings(settings?.bindings));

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
            linkHandler: {
                activate: (event, text) => {
                    if (event.metaKey) {
                        BrowserOpenURL(text);
                    }
                },
            },
        };
        if (current) {
            baseFontSize = current.fontSize;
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

    function refit() {        if (!term) {
            return;
        }
        fit?.fit();
        ResizeTerminal(term.cols, term.rows).catch(console.error);
    }

    function applyFontSize() {
        if (!term) {
            return;
        }
        const size = Math.min(maxFontSize, Math.max(minFontSize, Math.round(baseFontSize * zoom)));
        term.options.fontSize = size;
        refit();
    }

    function zoomBy(direction: 'in' | 'out' | 'reset') {
        if (direction === 'reset') {
            zoom = 1;
        } else {
            const factor = direction === 'in' ? zoomStep : 1 / zoomStep;
            zoom = Math.min(4, Math.max(0.5, zoom * factor));
        }
        applyFontSize();
    }

    function openFind() {
        findOpen = true;
        tick().then(() => {
            findInput?.focus();
            findInput?.select();
        });
    }

    function closeFind() {
        findOpen = false;
        search?.clearDecorations();
        findTerm = '';
        term?.focus();
    }

    function nextMatch() {
        if (!findTerm || !search) {
            return;
        }
        try {
            search.findNext(findTerm, {regex: findRegex});
        } catch (error) {
            console.warn('termiz: find failed', error);
        }
    }

    function prevMatch() {
        if (!findTerm || !search) {
            return;
        }
        try {
            search.findPrevious(findTerm, {regex: findRegex});
        } catch (error) {
            console.warn('termiz: find failed', error);
        }
    }

    function toggleRegex() {
        findRegex = !findRegex;
        nextMatch();
    }

    function onFindInput() {
        if (!findTerm || !search) {
            search?.clearDecorations();
            return;
        }
        try {
            search.findNext(findTerm, {regex: findRegex, incremental: true});
        } catch (error) {
            console.warn('termiz: find failed', error);
        }
    }

    function progressWidth(): number {
        if (!progress) {
            return 0;
        }
        if (progress.value < 0) {
            return 30;
        }
        return Math.min(100, Math.max(0, progress.value));
    }

    function dispatch(action: string): boolean {
        if (!term) {
            return false;
        }
        const context: ActionContext = {
            terminal: term,
            search,
            find: {open: findOpen, term: findTerm, regex: findRegex},
            openFind,
            toggleRegex,
            nextMatch,
            prevMatch,
            zoom: zoomBy,
            notImplemented: (name: string) => console.debug(`termiz: ${name} is not implemented yet`),
        };
        return runAction(action, context);
    }

    function lookup(chord: string): string | undefined {
        // Find bindings only own their chords while the search field has
        // focus; otherwise Enter belongs to the program.
        if (findOpen && document.activeElement === findInput) {
            const findAction = indexes.find.get(chord);
            if (findAction) {
                return findAction;
            }
        }
        return indexes.global.get(chord);
    }

    function onFindKeydown(event: KeyboardEvent) {
        if (event.key === 'Escape') {
            event.preventDefault();
            closeFind();
            return;
        }
        const chord = chordFromEvent(event);
        if (!chord) {
            return;
        }
        const action = indexes.find.get(chord);
        if (action) {
            event.preventDefault();
            dispatch(action);
        }
    }

    // applySettings applies only the keys a reload reported (or everything when
    // keys is null), so unrelated runtime state such as a font zoom survives.
    function applySettings(target: Terminal, current: app.TerminalSettings, keys: string[] | null) {
        const fontChanged = wantsPrefix(keys, 'font.');
        if (fontChanged) {
            target.options.fontFamily = fontFamily(current.fontFamily);
            target.options.lineHeight = current.lineHeight;
            baseFontSize = current.fontSize;
            applyFontSize();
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
        search = new SearchAddon();
        term.loadAddon(fit);
        term.loadAddon(search);
        term.loadAddon(
            new WebLinksAddon((event, uri) => {
                if (event.metaKey) {
                    BrowserOpenURL(uri);
                }
            }),
        );
        term.loadAddon(new ImageAddon());

        term.open(host);
        fit.fit();

        const output = (payload: unknown) => {
            if (typeof payload !== 'string') {
                return;
            }
            const bytes = Uint8Array.from(atob(payload), (char) => char.charCodeAt(0));
            term!.write(bytes);
            TerminalOutputAck(bytes.length).catch(console.error);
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

        protocols = registerProtocols(term, {
            notify: (title, body) => {
                Notify(title, body).catch(console.error);
            },
            saveDownload: (name, data) => {
                SaveDownload(name, data).catch((error) => console.warn('termiz: download failed', error));
            },
            clipboard: (text) => {
                OSC52Clipboard(text).catch((error) => console.debug('termiz: OSC 52 ignored', error));
            },
            onProgress: (value) => {
                progress = value;
            },
            onCursor: (value) => {
                cursorShape = value;
            },
        });

        term.attachCustomKeyEventHandler((event) => {
            if (event.type !== 'keydown') {
                return true;
            }
            const chord = chordFromEvent(event);
            if (!chord) {
                return true;
            }
            const action = lookup(chord);
            if (!action) {
                return true;
            }
            return !dispatch(action);
        });

        StartTerminal(term.cols, term.rows).catch((error) => {
            term!.write(`\r\nFailed to start shell: ${String(error)}\r\n`);
        });

        term.focus();

        return () => {
            input.dispose();
            title.dispose();
            workingDir.dispose();
            protocols?.dispose();
            protocols = undefined;
            progress = null;
            cursorShape = 'default';
            observer.disconnect();
            EventsOff(outputEvent);
            EventsOff(exitEvent);
            term!.dispose();
            term = undefined;
            fit = undefined;
            search = undefined;
            StopTerminal().catch(console.error);
        };
    });
</script>

<div class="terminal-shell">
    {#if progress && progress.state !== 0}
        <div class="progress" class:error={progress.state === 2} class:warning={progress.state === 4} aria-hidden="true">
            <div
                class="progress-bar"
                class:indeterminate={progress.value < 0}
                style="width: {progressWidth()}%"
            ></div>
        </div>
    {/if}
    <div class="terminal" bind:this={host} style:cursor={cursorShape}></div>
    {#if findOpen}
        <div class="find-bar">
            <input
                bind:this={findInput}
                bind:value={findTerm}
                oninput={onFindInput}
                onkeydown={onFindKeydown}
                placeholder="Find"
                aria-label="Find in terminal"
                spellcheck="false"
            />
            <button type="button" class:active={findRegex} onclick={toggleRegex} title="Regex (Ctrl+R)">.*</button>
            <button type="button" onclick={prevMatch} title="Previous match (Shift+Enter)">↑</button>
            <button type="button" onclick={nextMatch} title="Next match (Enter)">↓</button>
            <button type="button" onclick={closeFind} title="Close (Esc)">×</button>
        </div>
    {/if}
</div>

<style>
    .terminal-shell {
        position: relative;
        height: 100%;
    }

    .terminal {
        height: 100%;
    }

    .find-bar {
        position: absolute;
        top: 0.5rem;
        right: 0.5rem;
        display: flex;
        align-items: center;
        gap: 0.25rem;
        padding: 0.25rem 0.35rem;
        border: 1px solid #444;
        border-radius: 6px;
        background: #1f2430;
        color: #e5e5e5;
        font: 12px/1.2 Menlo, Monaco, monospace;
        box-shadow: 0 2px 8px rgb(0 0 0 / 40%);
    }

    .find-bar input {
        width: 14rem;
        padding: 0.2rem 0.35rem;
        border: 1px solid #444;
        border-radius: 4px;
        background: #0d1117;
        color: inherit;
        font: inherit;
    }

    .find-bar button {
        min-width: 1.6rem;
        padding: 0.15rem 0.3rem;
        border: 1px solid transparent;
        border-radius: 4px;
        background: transparent;
        color: inherit;
        font: inherit;
        cursor: pointer;
    }

    .find-bar button:hover,
    .find-bar button.active {
        border-color: #444;
        background: #2b3240;
    }

    .progress {
        position: absolute;
        top: 0;
        right: 0;
        left: 0;
        z-index: 2;
        height: 3px;
        overflow: hidden;
        background: #2b3240;
    }

    .progress-bar {
        height: 100%;
        background: #58a6ff;
        transition: width 120ms linear;
    }

    .progress.error .progress-bar {
        background: #f14c4c;
    }

    .progress.warning .progress-bar {
        background: #e5e510;
    }

    .progress-bar.indeterminate {
        animation: progress-pulse 1.2s ease-in-out infinite;
    }

    @keyframes progress-pulse {
        0%,
        100% {
            opacity: 0.35;
        }

        50% {
            opacity: 1;
        }
    }
</style>
