<script lang="ts">
    import {chordFromEvent} from '../keys/chord';

    let {
        query = $bindable(''),
        regex = $bindable(false),
        caseSensitive = $bindable(false),
        count = null,
        findBindings,
        onSearch,
        onKeyAction,
        onClose,
    }: {
        query?: string;
        regex?: boolean;
        caseSensitive?: boolean;
        count?: {index: number; total: number} | null;
        findBindings: Map<string, string>;
        onSearch: (incremental: boolean) => void;
        onKeyAction: (action: string) => void;
        onClose: () => void;
    } = $props();

    let input: HTMLInputElement | undefined = $state();

    export function focus(): void {
        input?.focus();
        input?.select();
    }

    export function hasFocus(): boolean {
        return document.activeElement === input;
    }

    function onKeydown(event: KeyboardEvent) {
        if (event.key === 'Escape') {
            event.preventDefault();
            onClose();
            return;
        }
        const chord = chordFromEvent(event);
        if (!chord) {
            return;
        }
        const action = findBindings.get(chord);
        if (action) {
            event.preventDefault();
            onKeyAction(action);
        }
    }

    function toggleRegex() {
        regex = !regex;
        onSearch(true);
    }

    function toggleCase() {
        caseSensitive = !caseSensitive;
        onSearch(true);
    }

    function countLabel(): string {
        if (!query || !count) {
            return '';
        }
        if (count.total === 0) {
            return 'no results';
        }
        return `${count.index + 1}/${count.total}`;
    }
</script>

<div class="find-bar">
    <input
        bind:this={input}
        bind:value={query}
        oninput={() => onSearch(true)}
        onkeydown={onKeydown}
        placeholder="Find"
        aria-label="Find in terminal"
        spellcheck="false"
    />
    <span class="count">{countLabel()}</span>
    <button type="button" class:active={caseSensitive} onmousedown={(event) => event.preventDefault()} onclick={toggleCase} title="Match case">Aa</button>
    <button type="button" class:active={regex} onmousedown={(event) => event.preventDefault()} onclick={toggleRegex} title="Regex (Ctrl+R)">.*</button>
    <button type="button" onmousedown={(event) => event.preventDefault()} onclick={() => onKeyAction('prev-match')} title="Previous match (Shift+Enter)">↑</button>
    <button type="button" onmousedown={(event) => event.preventDefault()} onclick={() => onKeyAction('next-match')} title="Next match (Enter)">↓</button>
    <button type="button" onmousedown={(event) => event.preventDefault()} onclick={onClose} title="Close (Esc)">×</button>
</div>

<style>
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

    .count {
        min-width: 4.5rem;
        color: #9aa4b2;
        text-align: right;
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
</style>
