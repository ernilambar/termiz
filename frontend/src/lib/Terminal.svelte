<script lang="ts">
    import {onMount} from 'svelte';
    import {FitAddon} from '@xterm/addon-fit';
    import {Terminal} from '@xterm/xterm';
    import '@xterm/xterm/css/xterm.css';
    import {Echo, Greeting} from '../../wailsjs/go/main/App';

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

        const observer = new ResizeObserver(() => fit.fit());
        observer.observe(host);

        let disposed = false;

        const input = term.onData(async (data) => {
            try {
                const output = await Echo(data);
                if (!disposed) {
                    term.write(output);
                }
            } catch (err) {
                console.error(err);
            }
        });

        Greeting()
            .then((greeting) => {
                if (!disposed) {
                    term.write(greeting);
                }
            })
            .catch(console.error);

        term.focus();

        return () => {
            disposed = true;
            input.dispose();
            observer.disconnect();
            term.dispose();
        };
    });
</script>

<div class="terminal" bind:this={host}></div>

<style>
    .terminal {
        height: 100%;
    }
</style>
