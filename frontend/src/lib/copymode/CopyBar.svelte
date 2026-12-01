<script lang="ts">
    let {
        lineMode,
        visual,
        status,
        searchOpen,
        direction,
        searchTerm = $bindable(''),
        onSearchSubmit,
        onCancel,
    }: {
        lineMode: boolean;
        visual: boolean;
        status: string;
        searchOpen: boolean;
        direction: 1 | -1;
        searchTerm?: string;
        onSearchSubmit: () => void;
        onCancel: () => void;
    } = $props();

    let input: HTMLInputElement | undefined = $state();

    export function focus(): void {
        input?.focus();
    }

    function onKeydown(event: KeyboardEvent) {
        if (event.key === 'Escape') {
            event.preventDefault();
            onCancel();
            return;
        }
        if (event.key === 'Enter') {
            event.preventDefault();
            onSearchSubmit();
        }
    }
</script>

<div class="copy-bar">
    {#if searchOpen}
        <input
            bind:this={input}
            bind:value={searchTerm}
            onkeydown={onKeydown}
            placeholder={direction > 0 ? 'Search forward' : 'Search backward'}
            aria-label="Copy mode search"
            spellcheck="false"
        />
    {:else}
        <span class="mode">{lineMode ? 'VISUAL LINE' : visual ? 'VISUAL' : 'COPY'}</span>
        <span class="position">{status}</span>
        <span class="help">h j k l · v/V · y yank · / ? · Esc</span>
    {/if}
</div>

<style>
    .copy-bar {
        position: absolute;
        bottom: 0.5rem;
        left: 0.5rem;
        z-index: 3;
        display: flex;
        align-items: center;
        gap: 0.5rem;
        max-width: calc(100% - 1rem);
        padding: 0.25rem 0.5rem;
        border: 1px solid #444;
        border-radius: 6px;
        background: #1f2430;
        color: #e5e5e5;
        font: 12px/1.2 Menlo, Monaco, monospace;
    }

    .mode {
        color: #f5f543;
        font-weight: bold;
    }

    .help {
        color: #9aa4b2;
    }

    input {
        width: 16rem;
        padding: 0.2rem 0.35rem;
        border: 1px solid #444;
        border-radius: 4px;
        background: #0d1117;
        color: inherit;
        font: inherit;
    }
</style>
