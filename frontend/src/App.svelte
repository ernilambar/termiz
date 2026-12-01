<script lang="ts">
    import { onMount } from 'svelte';
    import TerminalView from './lib/Terminal.svelte';
    import { TerminalSettings } from '../wailsjs/go/app/App';
    import { EventsOff, EventsOn } from '../wailsjs/runtime/runtime';

    const settingsEvent = 'settings:changed';
    const maxPadding = 64;

    let padding = $state(8);

    function applySettings(settings: { padding?: number }) {
        const next = Number(settings?.padding);
        if (Number.isFinite(next)) {
            padding = Math.min(maxPadding, Math.max(0, next));
        }
    }

    onMount(() => {
        TerminalSettings().then(applySettings).catch(console.error);
        EventsOn(settingsEvent, applySettings);

        return () => {
            EventsOff(settingsEvent);
        };
    });
</script>

<div class="shell" style="padding: {padding}px">
    <TerminalView />
</div>

<style>
    .shell {
        box-sizing: border-box;
        width: 100%;
        height: 100%;
    }
</style>
