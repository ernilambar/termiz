import {describe, expect, it} from 'vitest';
import type {IDisposable, Terminal} from '@xterm/xterm';
import {registerColorScheme} from './scheme';

type CsiParams = (number | number[])[];

interface FakeTerminal {
    term: Terminal;
    input: string[];
    setMode(params: CsiParams): boolean;
    resetMode(params: CsiParams): boolean;
    requestMode(params: CsiParams): boolean;
    query(params: CsiParams): boolean;
    handlerCount(): number;
}

function fakeTerminal(): FakeTerminal {
    const handlers = new Map<string, (params: CsiParams) => boolean>();
    const input: string[] = [];
    const term = {
        parser: {
            registerCsiHandler(
                id: {prefix?: string; intermediates?: string; final: string},
                callback: (params: CsiParams) => boolean,
            ): IDisposable {
                const key = `${id.prefix ?? ''}${id.intermediates ?? ''}${id.final}`;
                handlers.set(key, callback);
                return {
                    dispose: () => {
                        handlers.delete(key);
                    },
                };
            },
        },
        input: (data: string) => {
            input.push(data);
        },
    };
    return {
        term: term as unknown as Terminal,
        input,
        setMode: (params) => handlers.get('?h')!(params),
        resetMode: (params) => handlers.get('?l')!(params),
        requestMode: (params) => handlers.get('?$p')!(params),
        query: (params) => handlers.get('?n')!(params),
        handlerCount: () => handlers.size,
    };
}

describe('color scheme reporting', () => {
    it('stays silent until the program enables the mode', () => {
        const fake = fakeTerminal();
        const scheme = registerColorScheme(fake.term);

        scheme.report(true);
        expect(fake.input).toEqual([]);
    });

    it('does not report when the mode is set', () => {
        const fake = fakeTerminal();
        const scheme = registerColorScheme(fake.term);

        scheme.report(true);
        expect(fake.setMode([2031])).toBe(false);
        expect(fake.input).toEqual([]);
    });

    it('follows theme changes once the mode is set', () => {
        const fake = fakeTerminal();
        const scheme = registerColorScheme(fake.term);

        fake.setMode([2031]);
        scheme.report(true);
        scheme.report(true);
        scheme.report(false);
        expect(fake.input).toEqual(['\x1b[?997;2n', '\x1b[?997;1n']);
    });

    it('answers a scheme query whether or not the mode is set', () => {
        const fake = fakeTerminal();
        const scheme = registerColorScheme(fake.term);

        expect(fake.query([996])).toBe(true);
        scheme.report(true);
        fake.setMode([2031]);
        expect(fake.query([996])).toBe(true);
        expect(fake.input).toEqual(['\x1b[?997;1n', '\x1b[?997;2n']);
    });

    it('answers a mode request with the current state', () => {
        const fake = fakeTerminal();
        registerColorScheme(fake.term);

        expect(fake.requestMode([2031])).toBe(true);
        fake.setMode([2031]);
        fake.requestMode([2031]);
        fake.resetMode([2031]);
        fake.requestMode([2031]);
        expect(fake.input).toEqual(['\x1b[?2031;2$y', '\x1b[?2031;1$y', '\x1b[?2031;2$y']);
    });

    it('stops reporting after a reset or dispose', () => {
        const fake = fakeTerminal();
        const scheme = registerColorScheme(fake.term);

        fake.setMode([2031]);
        fake.resetMode([2031]);
        scheme.report(true);
        expect(fake.input).toEqual([]);

        scheme.dispose();
        expect(fake.handlerCount()).toBe(0);
    });

    it('leaves other modes and queries to xterm', () => {
        const fake = fakeTerminal();
        const scheme = registerColorScheme(fake.term);

        expect(fake.setMode([1, 2031, 25])).toBe(false);
        expect(fake.resetMode([25])).toBe(false);
        expect(fake.requestMode([25])).toBe(false);
        expect(fake.query([6])).toBe(false);
        expect(fake.input).toEqual([]);

        scheme.report(true);
        expect(fake.input).toEqual(['\x1b[?997;2n']);
    });
});
