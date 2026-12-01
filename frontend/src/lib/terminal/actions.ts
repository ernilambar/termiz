import type {SearchAddon} from '@xterm/addon-search';
import type {Terminal} from '@xterm/xterm';
import {ClipboardGetText, ClipboardSetText} from '../../../wailsjs/runtime/runtime';

export interface FindState {
    open: boolean;
    term: string;
    regex: boolean;
}

export interface ActionContext {
    terminal: Terminal;
    search: SearchAddon | undefined;
    find: FindState;
    openFind: () => void;
    toggleRegex: () => void;
    nextMatch: () => void;
    prevMatch: () => void;
    zoom: (direction: 'in' | 'out' | 'reset') => void;
    copyMode: () => void;
    hints: (copy: boolean) => void;
    prevPrompt: () => void;
    nextPrompt: () => void;
    jumpFailure: () => void;
    jumpFailureNext: () => void;
    copyFailure: () => void;
    selectOutput: () => void;
    notImplemented: (action: string) => void;
}

// runAction performs a bound terminal action and reports whether the key was
// consumed. Actions that land in later phases are consumed and logged so a
// binding never silently falls through to the program.
export function runAction(action: string, ctx: ActionContext): boolean {
    const terminal = ctx.terminal;

    switch (action) {
        case 'copy': {
            const selection = terminal.getSelection();
            if (selection) {
                ClipboardSetText(selection).catch(console.error);
            }
            return true;
        }
        case 'paste':
            ClipboardGetText()
                .then((text) => {
                    if (text) {
                        terminal.paste(text);
                    }
                })
                .catch(console.error);
            return true;
        case 'select-all':
            terminal.selectAll();
            return true;
        case 'find':
            ctx.openFind();
            return true;
        case 'toggle-regex':
            if (!ctx.find.open) {
                return false;
            }
            ctx.toggleRegex();
            return true;
        case 'next-match':
            if (!ctx.find.open) {
                return false;
            }
            ctx.nextMatch();
            return true;
        case 'prev-match':
            if (!ctx.find.open) {
                return false;
            }
            ctx.prevMatch();
            return true;
        case 'font-inc':
            ctx.zoom('in');
            return true;
        case 'font-dec':
            ctx.zoom('out');
            return true;
        case 'font-reset':
            ctx.zoom('reset');
            return true;
        case 'scroll-page-up':
            terminal.scrollPages(-1);
            return true;
        case 'scroll-page-down':
            terminal.scrollPages(1);
            return true;
        case 'scroll-top':
            terminal.scrollToTop();
            return true;
        case 'scroll-bottom':
            terminal.scrollToBottom();
            return true;

        case 'copy-mode':
            ctx.copyMode();
            return true;
        case 'hints':
            ctx.hints(false);
            return true;
        case 'hints-copy':
            ctx.hints(true);
            return true;
        case 'prev-prompt':
            ctx.prevPrompt();
            return true;
        case 'next-prompt':
            ctx.nextPrompt();
            return true;
        case 'jump-failure':
            ctx.jumpFailure();
            return true;
        case 'jump-failure-next':
            ctx.jumpFailureNext();
            return true;
        case 'copy-failure':
            ctx.copyFailure();
            return true;
        case 'select-output':
            ctx.selectOutput();
            return true;

        default:
            ctx.notImplemented(action);
            return true;
    }
}
