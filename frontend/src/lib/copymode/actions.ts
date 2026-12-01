import type {SearchAddon} from '@xterm/addon-search';
import type {Terminal} from '@xterm/xterm';
import {lineText} from '../terminal/buffer';
import {reduceCopy, type CopyAction, type CopyEnv, type CopyState} from './state';

export interface CopyActionDeps {
    search: SearchAddon | undefined;
    clipboard: (text: string) => void;
    openSearch: (direction: 1 | -1) => void;
    exit: () => void;
    lastSearch: () => string;
}

// runCopyAction applies one bound copy-mode action. It returns the next state,
// or null when the mode ended (exit, yank).
export function runCopyAction(
    state: CopyState,
    action: string,
    env: CopyEnv,
    terminal: Terminal,
    deps: CopyActionDeps,
): CopyState | null {
    switch (action) {
        case 'copy-mode.exit':
            deps.exit();
            return null;
        case 'copy-mode.yank': {
            // Without a visual selection, yank the current line.
            const text = state.anchor ? terminal.getSelection() : lineText(terminal, state.cursor.y);
            if (text) {
                deps.clipboard(text);
            }
            deps.exit();
            return null;
        }
        case 'copy-mode.search-fwd':
            deps.openSearch(1);
            return state;
        case 'copy-mode.search-back':
            deps.openSearch(-1);
            return state;
        case 'copy-mode.next-match':
            if (deps.lastSearch() && deps.search) {
                deps.search.findNext(deps.lastSearch(), {regex: false});
            }
            return state;
        case 'copy-mode.prev-match':
            if (deps.lastSearch() && deps.search) {
                deps.search.findPrevious(deps.lastSearch(), {regex: false});
            }
            return state;
        default:
            return reduceCopy(state, action.replace('copy-mode.', '') as CopyAction, env);
    }
}
