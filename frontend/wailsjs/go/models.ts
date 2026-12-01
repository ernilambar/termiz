export namespace app {
	
	export class ThemeView {
	    name: string;
	    background: string;
	    foreground: string;
	    cursor: string;
	    cursorAccent: string;
	    selectionBackground: string;
	    selectionForeground: string;
	    ansi: string[];
	    light: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ThemeView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.background = source["background"];
	        this.foreground = source["foreground"];
	        this.cursor = source["cursor"];
	        this.cursorAccent = source["cursorAccent"];
	        this.selectionBackground = source["selectionBackground"];
	        this.selectionForeground = source["selectionForeground"];
	        this.ansi = source["ansi"];
	        this.light = source["light"];
	    }
	}
	export class TerminalSettings {
	    padding: number;
	    fontFamily: string;
	    fontSize: number;
	    lineHeight: number;
	    fontWeight: number;
	    fontBoldWeight: number;
	    letterSpacing: number;
	    ligatures: boolean;
	    scrollback: number;
	    cursorStyle: string;
	    cursorBlink: boolean;
	    cursorLock: boolean;
	    cursorWidth: number;
	    cursorInactiveStyle: string;
	    optionIsMeta: boolean;
	    optionClickForcesSelection: boolean;
	    copyOnSelect: boolean;
	    rightClickSelectsWord: boolean;
	    bell: string;
	    theme: ThemeView;
	    bindings: keys.Bindings;
	
	    static createFrom(source: any = {}) {
	        return new TerminalSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.padding = source["padding"];
	        this.fontFamily = source["fontFamily"];
	        this.fontSize = source["fontSize"];
	        this.lineHeight = source["lineHeight"];
	        this.fontWeight = source["fontWeight"];
	        this.fontBoldWeight = source["fontBoldWeight"];
	        this.letterSpacing = source["letterSpacing"];
	        this.ligatures = source["ligatures"];
	        this.scrollback = source["scrollback"];
	        this.cursorStyle = source["cursorStyle"];
	        this.cursorBlink = source["cursorBlink"];
	        this.cursorLock = source["cursorLock"];
	        this.cursorWidth = source["cursorWidth"];
	        this.cursorInactiveStyle = source["cursorInactiveStyle"];
	        this.optionIsMeta = source["optionIsMeta"];
	        this.optionClickForcesSelection = source["optionClickForcesSelection"];
	        this.copyOnSelect = source["copyOnSelect"];
	        this.rightClickSelectsWord = source["rightClickSelectsWord"];
	        this.bell = source["bell"];
	        this.theme = this.convertValues(source["theme"], ThemeView);
	        this.bindings = this.convertValues(source["bindings"], keys.Bindings);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace keys {
	
	export class Bindings {
	    global: Record<string, Array<string>>;
	    find: Record<string, Array<string>>;
	    failure: Record<string, Array<string>>;
	    copyMode: Record<string, Array<string>>;
	
	    static createFrom(source: any = {}) {
	        return new Bindings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.global = source["global"];
	        this.find = source["find"];
	        this.failure = source["failure"];
	        this.copyMode = source["copyMode"];
	    }
	}

}

