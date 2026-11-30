import '@xterm/xterm/css/xterm.css';
import './style.css';

import {Terminal} from '@xterm/xterm';
import {FitAddon} from '@xterm/addon-fit';
import {Echo, Greeting} from '../wailsjs/go/main/App';

async function main() {
    const app = document.querySelector<HTMLDivElement>('#app')!;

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

    term.open(app);
    fit.fit();

    const observer = new ResizeObserver(() => fit.fit());
    observer.observe(app);

    term.write(await Greeting());

    term.onData(async (data) => {
        try {
            term.write(await Echo(data));
        } catch (err) {
            console.error(err);
        }
    });

    term.focus();
}

main().catch(console.error);
