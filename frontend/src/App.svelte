<script lang="ts">
    import {onMount} from 'svelte';
    import TerminalView from './lib/Terminal.svelte';
    import {app} from '../wailsjs/go/models';
    import {TerminalSettings} from '../wailsjs/go/app/App';
    import {EventsOff, EventsOn} from '../wailsjs/runtime/runtime';

    const appliedEvent = 'config:applied';
    const maxPadding = 64;

    // Mirrors the Go ConfigApplied event payload. It is declared here because
    // Wails only generates models for types reachable from bound methods.
    interface ConfigPatch {
        settings: app.TerminalSettings;
        changed: string[];
    }

    let settings = $state<app.TerminalSettings | null>(null);
    // null means "apply everything" (initial load); a list limits the next
    // application to the keys a live reload actually changed.
    let changed = $state<string[] | null>(null);

    function setBackground(next: app.TerminalSettings) {
        if (next.theme?.background) {
            document.body.style.background = next.theme.background;
        }
    }

    function applyInitial(next: app.TerminalSettings) {
        settings = next;
        changed = null;
        setBackground(next);
    }

    function applyPatch(payload: ConfigPatch) {
        if (!payload?.settings || !Array.isArray(payload.changed) || payload.changed.length === 0) {
            return;
        }
        settings = payload.settings;
        changed = payload.changed;
        if (payload.changed.includes('theme.name')) {
            setBackground(payload.settings);
        }
    }

    function padding(): number {
        const value = Number(settings?.padding ?? 8);
        return Number.isFinite(value) ? Math.min(maxPadding, Math.max(0, value)) : 8;
    }

    onMount(() => {
        TerminalSettings().then(applyInitial).catch(console.error);
        EventsOn(appliedEvent, applyPatch);

        return () => {
            EventsOff(appliedEvent);
        };
    });
</script>

<div class="shell" style="padding: {padding()}px">
    <TerminalView {settings} {changed} />
</div>

<style>
    .shell {
        box-sizing: border-box;
        width: 100%;
        height: 100%;
    }
</style>
