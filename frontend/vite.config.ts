import {svelte} from '@sveltejs/vite-plugin-svelte';
import {defineConfig} from 'vite';

// wails.json owns the app name; keep the window title in sync with it.
import wailsConfig from '../wails.json' with {type: 'json'};

export default defineConfig({
    plugins: [
        svelte(),
        {
            name: 'app-title',
            transformIndexHtml: (html) => html.replace('%APP_TITLE%', wailsConfig.info.productName),
        },
    ],
});
