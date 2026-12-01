import type {FontWeight, ITerminalOptions, ITheme} from '@xterm/xterm';
import type {app} from '../../../wailsjs/go/models';
import {BrowserOpenURL} from '../../../wailsjs/runtime/runtime';

// xterm.js defaults to 1000 rows; the config's 0 means "library default".
export const libraryScrollback = 1000;

const fontFallbacks = 'Menlo, Monaco, "SF Mono", "SFMono-Regular", Consolas, "Liberation Mono", monospace';

export function fontFamily(family: string | undefined): string {
    const name = (family ?? '').trim();
    if (!name) {
        return fontFallbacks;
    }
    if (/^(monospace|sans-serif|serif|ui-monospace)$/i.test(name) || /^".*"$|^'.*'$/.test(name)) {
        return `${name}, ${fontFallbacks}`;
    }
    return `"${name.replaceAll('"', '')}", ${fontFallbacks}`;
}

export function scrollback(rows: number): number {
    if (rows < 0) {
        return 0;
    }
    if (rows === 0) {
        return libraryScrollback;
    }
    return rows;
}

export function cursorStyle(style: string | undefined): 'block' | 'underline' | 'bar' {
    switch (style) {
        case 'underline':
        case 'bar':
            return style;
        default:
            return 'block';
    }
}

export function cursorInactiveStyle(
    style: string | undefined,
): 'outline' | 'block' | 'bar' | 'underline' | 'none' {
    switch (style) {
        case 'block':
        case 'bar':
        case 'underline':
        case 'none':
            return style;
        default:
            return 'outline';
    }
}

export function fontWeight(value: number | undefined, fallback: FontWeight): FontWeight {
    return typeof value === 'number' && Number.isFinite(value) ? value : fallback;
}

export function terminalTheme(theme: app.ThemeView): ITheme {
    const ansi = theme.ansi ?? [];
    return {
        background: theme.background,
        foreground: theme.foreground,
        cursor: theme.cursor,
        cursorAccent: theme.cursorAccent,
        selectionBackground: theme.selectionBackground,
        selectionForeground: theme.selectionForeground,
        black: ansi[0],
        red: ansi[1],
        green: ansi[2],
        yellow: ansi[3],
        blue: ansi[4],
        magenta: ansi[5],
        cyan: ansi[6],
        white: ansi[7],
        brightBlack: ansi[8],
        brightRed: ansi[9],
        brightGreen: ansi[10],
        brightYellow: ansi[11],
        brightBlue: ansi[12],
        brightMagenta: ansi[13],
        brightCyan: ansi[14],
        brightWhite: ansi[15],
    };
}

// terminalOptions builds the constructor options from a full settings snapshot.
export function terminalOptions(current: app.TerminalSettings | null): ITerminalOptions {
    const options: ITerminalOptions = {
        allowProposedApi: true,
        cursorBlink: true,
        cursorInactiveStyle: 'outline',
        cursorWidth: 1,
        fontWeight: 'normal',
        fontWeightBold: 'bold',
        letterSpacing: 0,
        macOptionClickForcesSelection: true,
        rightClickSelectsWord: true,
        linkHandler: {
            activate: (event, text) => {
                if (event.metaKey) {
                    BrowserOpenURL(text);
                }
            },
        },
    };
    if (current) {
        options.fontFamily = fontFamily(current.fontFamily);
        options.fontSize = current.fontSize;
        options.lineHeight = current.lineHeight;
        options.fontWeight = fontWeight(current.fontWeight, 'normal');
        options.fontWeightBold = fontWeight(current.fontBoldWeight, 'bold');
        options.letterSpacing = current.letterSpacing;
        options.scrollback = scrollback(current.scrollback);
        options.cursorStyle = cursorStyle(current.cursorStyle);
        options.cursorBlink = current.cursorBlink;
        options.cursorWidth = current.cursorWidth;
        options.cursorInactiveStyle = cursorInactiveStyle(current.cursorInactiveStyle);
        options.macOptionIsMeta = current.optionIsMeta;
        options.macOptionClickForcesSelection = current.optionClickForcesSelection;
        options.rightClickSelectsWord = current.rightClickSelectsWord;
        options.theme = terminalTheme(current.theme);
    }
    return options;
}
