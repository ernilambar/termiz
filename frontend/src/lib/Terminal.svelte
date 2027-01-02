<script lang="ts">
    import {onMount, tick} from 'svelte';
    import {FitAddon} from '@xterm/addon-fit';
    import {ImageAddon} from '@xterm/addon-image';
    import {SearchAddon} from '@xterm/addon-search';
    import {WebLinksAddon} from '@xterm/addon-web-links';
    import {Terminal} from '@xterm/xterm';
    import '@xterm/xterm/css/xterm.css';
    import {app} from '../../wailsjs/go/models';
    import * as App from '../../wailsjs/go/app/App';
    import {BrowserOpenURL, ClipboardSetText, EventsOff, EventsOn} from '../../wailsjs/runtime/runtime';
    import CopyBar from './copymode/CopyBar.svelte';
    import {type CopyEnv, type CopyState, startCopy} from './copymode/state';
    import {runCopyAction} from './copymode/actions';
    import FindBar from './find/FindBar.svelte';
    import HintLayer from './hints/HintLayer.svelte';
    import {findHints, isLabelPrefix, labelsFor, resolveLabel, type Hint} from './hints/hints';
    import {chordFromEvent} from './keys/chord';
    import {indexBindings} from './keys/index';
    import {type ActionContext, runAction} from './terminal/actions';
    import {bufferEnv, renderCopySelection} from './terminal/buffer';
    import type {Point} from './copymode/state';
    import type {MarkInfo} from './terminal/navigation';
    import {
        failedCommandText,
        jumpToFailureAbove,
        jumpToFailureBelow,
        jumpToNextPrompt,
        jumpToPreviousPrompt,
        selectLastOutput,
    } from './terminal/prompt';
    import {
        cursorInactiveStyle,
        cursorStyle,
        fontFamily,
        fontWeight,
        scrollback,
        terminalOptions,
        terminalTheme,
    } from './terminal/options';
    import {type Progress, registerProtocols, type ProtocolHandle} from './terminal/protocols';
    import {type ColorSchemeHandle, registerColorScheme} from './terminal/scheme';
    import FailureBox from './terminal/FailureBox.svelte';

    const outputEvent = 'terminal:output';
    const resetCursorStyle = '\x1b[0 q';
    const minFontSize = 6;
    const maxFontSize = 72;
    const zoomStep = 1.1;

    interface FindBarApi {
        focus(): void;
        hasFocus(): boolean;
    }

    interface CopyBarApi {
        focus(): void;
    }

    interface HintState {
        items: Hint[];
        labels: string[];
        typed: string;
        copy: boolean;
        top: number;
    }

    let {
        settings = null,
        changed = null,
    }: {
        settings?: app.TerminalSettings | null;
        changed?: string[] | null;
    } = $props();

    let host: HTMLDivElement | undefined = $state();
    let findBar = $state<FindBarApi>();
    let copyBar = $state<CopyBarApi>();
    let term: Terminal | undefined;
    let fit: FitAddon | undefined;
    let search: SearchAddon | undefined;
    let protocols: ProtocolHandle | undefined;
    let colorScheme: ColorSchemeHandle | undefined;

    let findOpen = $state(false);
    let findTerm = $state('');
    let findRegex = $state(false);
    let findCase = $state(false);
    let findCount = $state<{index: number; total: number} | null>(null);

    let copy = $state<CopyState | null>(null);
    let copyStatus = $state('');
    let copySearchOpen = $state(false);
    let copySearchTerm = $state('');
    let copySearchDirection = $state<1 | -1>(1);
    let lastCopySearch = '';

    let hintState = $state<HintState | null>(null);
    let failure = $state<{exitCode: number; text: string} | null>(null);
    let failurePoint: MarkInfo | null = null;

    let progress = $state<Progress | null>(null);
    let cursorShape = $state('default');
    let baseFontSize = 14;
    let zoom = 1;
    let bellMode: 'none' | 'visual' | 'notification' = 'none';
    let bellNonce = $state(0);
    let copyOnSelect = false;

    const indexes = $derived(indexBindings(settings?.bindings));

    function wants(keys: string[] | null, key: string): boolean {
        return keys === null || keys.includes(key);
    }

    function wantsPrefix(keys: string[] | null, prefix: string): boolean {
        return keys === null || keys.some((key) => key.startsWith(prefix));
    }

    // ---- font zoom -------------------------------------------------------

    function refit() {
        if (!term) {
            return;
        }
        fit?.fit();
        App.ResizeTerminal(term.cols, term.rows).catch(console.error);
    }

    function saveSelection(): {start: Point; end: Point} | null {
        const range = term?.getSelectionPosition();
        if (!range) {
            return null;
        }
        return {
            start: {x: range.start.x, y: range.start.y},
            end: {x: range.end.x, y: range.end.y},
        };
    }

    function restoreSelection(saved: {start: Point; end: Point} | null) {
        if (!term || !saved) {
            return;
        }
        if (saved.start.y === saved.end.y) {
            term.select(saved.start.x, saved.start.y, Math.max(1, saved.end.x - saved.start.x + 1));
            return;
        }
        const rows = saved.end.y - saved.start.y + 1;
        term.select(0, saved.start.y, rows * term.cols);
    }

    function applyFontSize() {
        if (!term) {
            return;
        }
        const saved = saveSelection();
        const size = Math.min(maxFontSize, Math.max(minFontSize, Math.round(baseFontSize * zoom)));
        term.options.fontSize = size;
        refit();
        restoreSelection(saved);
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

    // ---- find ------------------------------------------------------------

    function searchOptions(incremental = false) {
        return {regex: findRegex, caseSensitive: findCase, incremental};
    }

    function openFind() {
        findOpen = true;
        tick().then(() => {
            findBar?.focus();
            runFind(true);
        });
    }

    function runFind(incremental = false) {
        if (!search) {
            return;
        }
        if (!findTerm) {
            search.clearDecorations();
            findCount = null;
            return;
        }
        try {
            search.findNext(findTerm, searchOptions(incremental));
        } catch (error) {
            console.warn('termiz: find failed', error);
        }
    }

    function nextMatch() {
        if (!search || !findTerm) {
            return;
        }
        try {
            search.findNext(findTerm, searchOptions());
        } catch (error) {
            console.warn('termiz: find failed', error);
        }
    }

    function prevMatch() {
        if (!search || !findTerm) {
            return;
        }
        try {
            search.findPrevious(findTerm, searchOptions());
        } catch (error) {
            console.warn('termiz: find failed', error);
        }
    }

    function toggleRegex() {
        findRegex = !findRegex;
        runFind(true);
    }

    function closeFind() {
        findOpen = false;
        findTerm = '';
        findCount = null;
        search?.clearDecorations();
        term?.focus();
    }

    // ---- copy mode -------------------------------------------------------

    function markInfos(): MarkInfo[] {
        return (protocols?.marks ?? [])
            .filter((mark) => mark.prompt.line >= 0)
            .map((mark) => ({
                promptLine: mark.prompt.line,
                commandLine: mark.command?.line,
                outputLine: mark.output?.line,
                endLine: mark.finished?.line,
                exitCode: mark.exitCode,
            }));
    }

    function copyEnv(): CopyEnv | null {
        if (!term) {
            return null;
        }
        return bufferEnv(
            term,
            markInfos().map((mark) => mark.promptLine),
        );
    }

    function updateCopyStatus() {
        if (!copy) {
            copyStatus = '';
            return;
        }
        const mode = copy.lineMode ? ' · LINE' : copy.anchor ? ' · VISUAL' : '';
        copyStatus = `${copy.cursor.y + 1},${copy.cursor.x + 1}${mode}`;
    }

    function startCopyMode() {
        const env = copyEnv();
        if (!term || !env) {
            return;
        }
        const buffer = term.buffer.active;
        copy = startCopy(buffer.baseY + buffer.cursorY, buffer.cursorX, env);
        hintState = null;
        failure = null;
        if (term) {
            renderCopySelection(term, copy);
        }
        updateCopyStatus();
    }

    function endCopyMode() {
        copy = null;
        copyStatus = '';
        copySearchOpen = false;
        copySearchTerm = '';
        term?.clearSelection();
        term?.focus();
    }

    function openCopySearch(direction: 1 | -1) {
        copySearchDirection = direction;
        copySearchOpen = true;
        copySearchTerm = '';
        tick().then(() => copyBar?.focus());
    }

    function runCopySearch() {
        copySearchOpen = false;
        lastCopySearch = copySearchTerm;
        if (!term || !search || !copySearchTerm) {
            term?.focus();
            return;
        }
        try {
            if (copySearchDirection > 0) {
                search.findNext(copySearchTerm, {regex: false});
            } else {
                search.findPrevious(copySearchTerm, {regex: false});
            }
        } catch (error) {
            console.warn('termiz: copy-mode search failed', error);
        }
        term.focus();
    }

    function cancelCopySearch() {
        copySearchOpen = false;
        copySearchTerm = '';
        term?.focus();
    }

    function executeCopyAction(action: string) {
        const env = copyEnv();
        if (!term || !copy || !env) {
            return;
        }

        const next = runCopyAction(copy, action, env, term, {
            search,
            clipboard: (text) => ClipboardSetText(text).catch(console.error),
            openSearch: openCopySearch,
            exit: endCopyMode,
            lastSearch: () => lastCopySearch,
        });
        if (!next) {
            return;
        }
        copy = next;
        renderCopySelection(term, copy);
        updateCopyStatus();
    }

    // ---- hints -----------------------------------------------------------

    function startHints(copyHint: boolean) {
        if (!term) {
            return;
        }
        const buffer = term.buffer.active;
        const top = buffer.baseY;
        const lines = [];
        for (let row = 0; row < term.rows; row++) {
            const y = top + row;
            const line = buffer.getLine(y);
            if (line) {
                lines.push({y, text: line.translateToString(true)});
            }
        }
        const items = findHints(lines);
        if (items.length === 0) {
            return;
        }
        hintState = {items, labels: labelsFor(items.length), typed: '', copy: copyHint, top};
    }

    function activateHint(item: Hint, copyHint: boolean) {
        if (copyHint || !/^(https?|ftp|file):\/\//i.test(item.text)) {
            ClipboardSetText(item.text).catch(console.error);
            return;
        }
        BrowserOpenURL(item.text);
    }

    function handleHintKey(event: KeyboardEvent): boolean {
        if (!hintState) {
            return false;
        }
        if (event.key === 'Escape') {
            hintState = null;
            return true;
        }
        if (!/^[a-zA-Z]$/.test(event.key)) {
            return true;
        }
        const next = (hintState.typed + event.key.toLowerCase()).slice(0, 2);
        const exact = resolveLabel(hintState.labels, next);
        if (exact !== null) {
            activateHint(hintState.items[exact], hintState.copy);
            hintState = null;
            return true;
        }
        if (isLabelPrefix(hintState.labels, next)) {
            hintState = {...hintState, typed: next};
            return true;
        }
        hintState = null;
        return true;
    }

    function cellSize(): {width: number; height: number} {
        if (!host || !term) {
            return {width: 0, height: 0};
        }
        return {width: host.clientWidth / term.cols, height: host.clientHeight / term.rows};
    }

    // ---- prompt and failure navigation -----------------------------------

    function showFailure(mark: MarkInfo) {
        failurePoint = mark;
        failure = {
            exitCode: mark.exitCode ?? 1,
            text: term ? failedCommandText(term, mark) : '',
        };
    }

    function prevPromptAction() {
        if (term) {
            jumpToPreviousPrompt(term, markInfos());
        }
    }

    function nextPromptAction() {
        if (term) {
            jumpToNextPrompt(term, markInfos());
        }
    }

    function jumpFailureAction() {
        if (!term) {
            return;
        }
        const mark = jumpToFailureAbove(term, markInfos());
        if (mark) {
            showFailure(mark);
        }
    }

    function jumpFailureNextAction() {
        if (!term) {
            return;
        }
        const from = failurePoint ? failurePoint.promptLine : term.buffer.active.baseY;
        const mark = jumpToFailureBelow(term, markInfos(), from);
        if (mark) {
            showFailure(mark);
        }
    }

    function copyFailureAction() {
        if (!failure) {
            return;
        }
        ClipboardSetText(failure.text).catch(console.error);
        failure = null;
        failurePoint = null;
    }

    function selectOutputAction() {
        if (term) {
            selectLastOutput(term, markInfos());
        }
    }

    // ---- dispatch --------------------------------------------------------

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
            copyMode: startCopyMode,
            hints: startHints,
            prevPrompt: prevPromptAction,
            nextPrompt: nextPromptAction,
            jumpFailure: jumpFailureAction,
            jumpFailureNext: jumpFailureNextAction,
            copyFailure: copyFailureAction,
            selectOutput: selectOutputAction,
            notImplemented: (name: string) => console.debug(`termiz: ${name} is not implemented yet`),
        };
        return runAction(action, context);
    }

    function lookup(chord: string): string | undefined {
        // A visible failure box owns its chords (Enter copies the command).
        if (failure) {
            const failureAction = indexes.failure.get(chord);
            if (failureAction) {
                return failureAction;
            }
        }
        // Find bindings only own their chords while the search field has focus.
        if (findOpen && findBar?.hasFocus()) {
            const findAction = indexes.find.get(chord);
            if (findAction) {
                return findAction;
            }
        }
        return indexes.global.get(chord);
    }

    // ---- settings --------------------------------------------------------

    // The DOM renderer shapes each row as text, so the font's own ligature
    // features do the work; explicit settings make the config authoritative
    // in both directions.
    const ligaturesOn = '"calt" on, "liga" on';
    const ligaturesOff = '"calt" off, "liga" off, "dlig" off';

    function applyLigatures(target: Terminal, enabled: boolean) {
        if (target.element) {
            target.element.style.fontFeatureSettings = enabled ? ligaturesOn : ligaturesOff;
        }
    }

    function applySettings(target: Terminal, current: app.TerminalSettings, keys: string[] | null) {
        const fontChanged = wantsPrefix(keys, 'font.');
        if (fontChanged) {
            target.options.fontFamily = fontFamily(current.fontFamily);
            target.options.fontWeight = fontWeight(current.fontWeight, 'normal');
            target.options.fontWeightBold = fontWeight(current.fontBoldWeight, 'bold');
            target.options.letterSpacing = current.letterSpacing;
            target.options.lineHeight = current.lineHeight;
            baseFontSize = current.fontSize;
            applyFontSize();
        }

        if (wants(keys, 'font.ligatures')) {
            applyLigatures(target, current.ligatures);
        }

        if (wants(keys, 'terminal.scrollback_rows')) {
            target.options.scrollback = scrollback(current.scrollback);
        }

        if (wantsPrefix(keys, 'terminal.cursor_')) {
            target.options.cursorStyle = cursorStyle(current.cursorStyle);
            target.options.cursorBlink = current.cursorBlink;
            target.options.cursorWidth = current.cursorWidth;
            target.options.cursorInactiveStyle = cursorInactiveStyle(current.cursorInactiveStyle);
            if (current.cursorLock) {
                target.write(resetCursorStyle);
            }
        }

        if (wants(keys, 'terminal.option_is_meta')) {
            target.options.macOptionIsMeta = current.optionIsMeta;
        }

        if (wants(keys, 'terminal.option_click_forces_selection')) {
            target.options.macOptionClickForcesSelection = current.optionClickForcesSelection;
        }

        if (wants(keys, 'terminal.copy_on_select')) {
            copyOnSelect = current.copyOnSelect;
        }

        if (wants(keys, 'terminal.right_click_selects_word')) {
            target.options.rightClickSelectsWord = current.rightClickSelectsWord;
        }

        if (wants(keys, 'terminal.bell')) {
            bellMode = current.bell as typeof bellMode;
        }

        if (wants(keys, 'theme.name')) {
            target.options.theme = terminalTheme(current.theme);
            colorScheme?.report(current.theme.light);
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

    function ringBell() {
        if (bellMode === 'visual') {
            bellNonce += 1;
            return;
        }
        // A focused window already shows the terminal; notifying there is
        // noise and spends the shared notification budget.
        if (bellMode === 'notification' && !document.hasFocus()) {
            App.Notify('Bell', 'The terminal bell rang.').catch(console.error);
        }
    }

    // ---- lifecycle -------------------------------------------------------

    onMount(() => {
        if (!host) {
            return;
        }

        baseFontSize = settings?.fontSize ?? 14;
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

        const results = search.onDidChangeResults(({resultIndex, resultCount}) => {
            findCount = {index: resultIndex, total: resultCount};
        });

        const bell = term.onBell(ringBell);

        // A drag starts inside the terminal but may end anywhere, so the
        // release is caught on the document, as xterm itself does.
        const element = term.element;
        let selecting = false;
        const startSelection = (event: MouseEvent) => {
            selecting = event.button === 0;
        };
        const copySelection = (event: MouseEvent) => {
            if (!selecting || event.button !== 0) {
                return;
            }
            selecting = false;
            if (!copyOnSelect || copy) {
                return;
            }
            const selection = term?.getSelection();
            if (selection) {
                ClipboardSetText(selection).catch(console.error);
            }
        };
        element?.addEventListener('mousedown', startSelection, true);
        document.addEventListener('mouseup', copySelection);

        const output = (payload: unknown) => {
            if (typeof payload !== 'string') {
                return;
            }
            const bytes = Uint8Array.from(atob(payload), (char) => char.charCodeAt(0));
            // Ack once xterm has parsed the chunk, not when it is queued, so
            // the backend's pending limit throttles the program.
            term!.write(bytes, () => {
                App.TerminalOutputAck(bytes.length).catch(console.error);
            });
        };

        EventsOn(outputEvent, output);

        const observer = new ResizeObserver(() => {
            fit!.fit();
            App.ResizeTerminal(term!.cols, term!.rows).catch(console.error);
        });
        observer.observe(host);

        const input = term.onData((data) => {
            App.WriteTerminal(data).catch(console.error);
        });

        const title = term.onTitleChange((value) => {
            App.SetWindowTitle(value).catch(console.error);
        });

        colorScheme = registerColorScheme(term);
        colorScheme.report(Boolean(settings?.theme?.light));

        const workingDir = term.parser.registerOscHandler(7, (data) => {
            App.ReportWorkingDir(data).catch(console.error);
            return true;
        });

        protocols = registerProtocols(term, {
            notify: (title, body) => {
                App.Notify(title, body).catch(console.error);
            },
            saveDownload: (name, data) => {
                App.SaveDownload(name, data).catch((error) => console.warn('termiz: download failed', error));
            },
            clipboard: (text) => {
                App.OSC52Clipboard(text).catch((error) => console.debug('termiz: OSC 52 ignored', error));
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
            if (hintState) {
                return !handleHintKey(event);
            }
            if (copy) {
                const chord = chordFromEvent(event);
                const action = chord ? indexes.copyMode.get(chord) : undefined;
                if (action) {
                    executeCopyAction(action);
                }
                // Copy mode owns the keyboard while it is active.
                return false;
            }
            if (failure && event.key === 'Escape') {
                failure = null;
                failurePoint = null;
                return false;
            }
            const chord = chordFromEvent(event);
            if (!chord) {
                return true;
            }
            const action = lookup(chord);
            if (!action) {
                return true;
            }
            // The native Edit menu already pastes on Cmd+V; handling it here too pastes twice.
            if (action === 'paste' && chord === 'cmd+v') {
                return true;
            }
            return !dispatch(action);
        });

        App.StartTerminal(term.cols, term.rows).catch((error) => {
            term!.write(`\r\nFailed to start shell: ${String(error)}\r\n`);
        });

        term.focus();

        return () => {
            input.dispose();
            title.dispose();
            workingDir.dispose();
            results.dispose();
            bell.dispose();
            element?.removeEventListener('mousedown', startSelection, true);
            document.removeEventListener('mouseup', copySelection);
            protocols?.dispose();
            protocols = undefined;
            colorScheme?.dispose();
            colorScheme = undefined;
            progress = null;
            cursorShape = 'default';
            observer.disconnect();
            EventsOff(outputEvent);
            term!.dispose();
            term = undefined;
            fit = undefined;
            search = undefined;
            App.StopTerminal().catch(console.error);
        };
    });

    function progressWidth(): number {
        if (!progress) {
            return 0;
        }
        if (progress.value < 0) {
            return 30;
        }
        return Math.min(100, Math.max(0, progress.value));
    }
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
    {#if bellNonce > 0}
        {#key bellNonce}
            <div class="bell-flash" aria-hidden="true"></div>
        {/key}
    {/if}
    {#if copy}
        <CopyBar
            bind:this={copyBar}
            lineMode={copy.lineMode}
            visual={copy.anchor !== null}
            status={copyStatus}
            searchOpen={copySearchOpen}
            direction={copySearchDirection}
            bind:searchTerm={copySearchTerm}
            onSearchSubmit={runCopySearch}
            onCancel={cancelCopySearch}
        />
    {/if}
    {#if hintState}
        <HintLayer
            items={hintState.items}
            labels={hintState.labels}
            top={hintState.top}
            cellWidth={cellSize().width}
            cellHeight={cellSize().height}
        />
    {/if}
    {#if failure}
        <FailureBox exitCode={failure.exitCode} text={failure.text} />
    {/if}
    {#if findOpen}
        <FindBar
            bind:this={findBar}
            bind:query={findTerm}
            bind:regex={findRegex}
            bind:caseSensitive={findCase}
            count={findCount}
            findBindings={indexes.find}
            onSearch={(incremental) => runFind(incremental)}
            onKeyAction={(action) => dispatch(action)}
            onClose={closeFind}
        />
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

    .bell-flash {
        position: absolute;
        inset: 0;
        z-index: 1;
        pointer-events: none;
        background: rgba(128, 128, 128, 0.18);
        animation: bell-flash 180ms ease-out forwards;
    }

    @keyframes bell-flash {
        from {
            opacity: 0.9;
        }

        to {
            opacity: 0;
        }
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
