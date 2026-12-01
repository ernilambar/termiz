export namespace app {
	
	export class TerminalSettings {
	    padding: number;
	
	    static createFrom(source: any = {}) {
	        return new TerminalSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.padding = source["padding"];
	    }
	}

}

