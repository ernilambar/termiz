import type {keys} from '../../../wailsjs/go/models';

export interface BindingIndex {
    global: Map<string, string>;
    find: Map<string, string>;
    failure: Map<string, string>;
    copyMode: Map<string, string>;
}

// indexBindings turns action -> chords into chord -> action, per scope. The
// first chord listed for an action wins if a map somehow repeats one.
export function indexBindings(bindings: keys.Bindings | undefined): BindingIndex {
    return {
        global: indexScope(bindings?.global),
        find: indexScope(bindings?.find),
        failure: indexScope(bindings?.failure),
        copyMode: indexScope(bindings?.copyMode),
    };
}

function indexScope(scope: Record<string, string[]> | undefined): Map<string, string> {
    const index = new Map<string, string>();
    for (const [action, chords] of Object.entries(scope ?? {})) {
        for (const chord of chords) {
            if (!index.has(chord)) {
                index.set(chord, action);
            }
        }
    }
    return index;
}
