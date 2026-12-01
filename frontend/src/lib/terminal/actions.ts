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
        default:
            // Copy mode, hints and the OSC 133 jumps arrive in later phases.
            ctx.notImplemented(action);
            return true;
    }
}
