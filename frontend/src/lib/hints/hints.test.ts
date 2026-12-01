import {describe, expect, it} from 'vitest';
import {findHints, isLabelPrefix, labelsFor, resolveLabel} from './hints';

describe('findHints', () => {
    it('finds URLs with their coordinates', () => {
        const hints = findHints([{y: 0, text: 'see https://example.com/x for more'}]);
        expect(hints).toHaveLength(1);
        expect(hints[0]).toEqual({text: 'https://example.com/x', x: 4, y: 0});
    });

    it('finds paths, trimming punctuation', () => {
        const hints = findHints([{y: 2, text: 'open ~/Code/app or /usr/local/bin.'}]);
        expect(hints.map((hint) => hint.text)).toEqual(['~/Code/app', '/usr/local/bin']);
        expect(hints[0].x).toBe(5);
    });

    it('deduplicates overlapping URL and path matches', () => {
        const hints = findHints([{y: 0, text: 'https://example.com/a/b'}]);
        expect(hints).toHaveLength(1);
    });

    it('returns nothing for plain text', () => {
        expect(findHints([{y: 0, text: 'no links here'}])).toEqual([]);
    });

    it('keeps screen order across lines', () => {
        const hints = findHints([
            {y: 5, text: 'https://one.example'},
            {y: 7, text: 'https://two.example'},
        ]);
        expect(hints.map((hint) => hint.y)).toEqual([5, 7]);
    });
});

describe('labels', () => {
    it('generates single and double letter labels', () => {
        const labels = labelsFor(28);
        expect(labels.slice(0, 3)).toEqual(['a', 'b', 'c']);
        expect(labels[25]).toBe('z');
        expect(labels[26]).toBe('aa');
        expect(labels[27]).toBe('ab');
    });

    it('resolves exact labels and prefixes', () => {
        const labels = labelsFor(30);
        expect(resolveLabel(labels, 'b')).toBe(1);
        expect(resolveLabel(labels, 'aa')).toBe(26);
        expect(resolveLabel(labels, 'zzz')).toBeNull();
        expect(isLabelPrefix(labels, 'a')).toBe(true);
        expect(isLabelPrefix(labels, 'zzz')).toBe(false);
    });
});
