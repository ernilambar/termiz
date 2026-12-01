<script lang="ts">
    let {exitCode, text}: {exitCode: number; text: string} = $props();
</script>

<div class="failure-box">
    <span>Exit {exitCode}</span>
    <code>{text}</code>
    <span class="help">Enter copies · Esc dismisses</span>
</div>

<style>
    .failure-box {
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

    code {
        max-width: 40rem;
        overflow: hidden;
        color: #f14c4c;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .help {
        color: #9aa4b2;
    }
</style>
