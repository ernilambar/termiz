<script lang="ts">
    import {onMount} from 'svelte';
    import TerminalView from './lib/Terminal.svelte';
    import {app} from '../wailsjs/go/models';
    import {TerminalSettings} from '../wailsjs/go/app/App';
    import {EventsOff, EventsOn} from '../wailsjs/runtime/runtime';

    const settingsEvent = 'settings:changed';
    const maxPadding = 64;

    let settings = $state<app.TerminalSettings | null>(null);

    function applySettings(next: app.TerminalSettings) {
        settings = next;
        if (next.theme?.background) {
            document.body.style.background = next.theme.background;
        }
    }

    function padding(): number {
        const value = Number(settings?.padding ?? 8);
        return Number.isFinite(value) ? Math.min(maxPadding, Math.max(0, value)) : 8;
    }

    onMount(() => {
        TerminalSettings().then(applySettings).catch(console.error);
        EventsOn(settingsEvent, applySettings);

        return () => {
            EventsOff(settingsEvent);
        };
    });
</script>

<div class="shell" style="padding: {padding()}px">
    <TerminalView {settings} />
</div>

<style>
    .shell {
        box-sizing: border-box;
        width: 100%;
        height: 100%;
    }
</style>
