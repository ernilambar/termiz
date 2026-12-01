<script lang="ts">
    import {onMount} from 'svelte';
    import {FitAddon} from '@xterm/addon-fit';
    import {Terminal} from '@xterm/xterm';
    import '@xterm/xterm/css/xterm.css';
    import {ReportWorkingDir, ResizeTerminal, SetWindowTitle, StartTerminal, StopTerminal, WriteTerminal} from '../../wailsjs/go/app/App';
    import {EventsOff, EventsOn} from '../../wailsjs/runtime/runtime';

    const outputEvent = 'terminal:output';
    const exitEvent = 'terminal:exit';

    let host: HTMLDivElement | undefined = $state();

    onMount(() => {
        if (!host) {
            return;
        }

        const term = new Terminal({
            cursorBlink: true,
            fontFamily: '"SFMono-Regular", Menlo, Consolas, "Liberation Mono", monospace',
            fontSize: 14,
            lineHeight: 1.2,
            theme: {
                background: '#0d1117',
                foreground: '#c9d1d9',
                cursor: '#58a6ff',
                selectionBackground: '#264f78',
            },
        });
        const fit = new FitAddon();
        term.loadAddon(fit);

        term.open(host);
        fit.fit();

        const output = (payload: unknown) => {
            if (typeof payload !== 'string') {
                return;
            }
            term.write(Uint8Array.from(atob(payload), (char) => char.charCodeAt(0)));
        };

        EventsOn(outputEvent, output);
        EventsOn(exitEvent, () => term.write('\r\n[process exited]\r\n'));

        const observer = new ResizeObserver(() => {
            fit.fit();
            ResizeTerminal(term.cols, term.rows).catch(console.error);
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
            term.write(`\r\nFailed to start shell: ${String(error)}\r\n`);
        });

        term.focus();

        return () => {
            input.dispose();
            title.dispose();
            workingDir.dispose();
            observer.disconnect();
            EventsOff(outputEvent);
            EventsOff(exitEvent);
            term.dispose();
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
