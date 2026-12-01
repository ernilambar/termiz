<script lang="ts">
    import type {Hint} from './hints';

    let {
        items,
        labels,
        top,
        cellWidth,
        cellHeight,
    }: {
        items: Hint[];
        labels: string[];
        top: number;
        cellWidth: number;
        cellHeight: number;
    } = $props();
</script>

<div class="hint-layer">
    {#each items as item, index}
        <span
            class="hint"
            style="left: {item.x * cellWidth}px; top: {(item.y - top) * cellHeight}px"
            >{labels[index]}</span
        >
    {/each}
</div>

<style>
    .hint-layer {
        position: absolute;
        inset: 0;
        z-index: 2;
        pointer-events: none;
    }

    .hint {
        position: absolute;
        padding: 0 0.2rem;
        border-radius: 3px;
        background: #f5f543;
        color: #111;
        font: bold 11px/1.4 Menlo, Monaco, monospace;
    }
</style>
