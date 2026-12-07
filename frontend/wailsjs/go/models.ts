export namespace main {
	
	export class ImportRequest {
	    path: string;
	    family: string;
	    size: number;
	    color: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.family = source["family"];
	        this.size = source["size"];
	        this.color = source["color"];
	    }
	}
	export class ImportResult {
	    track: string;
	    count: number;
	    start: number;
	    end: number;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.track = source["track"];
	        this.count = source["count"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.warnings = source["warnings"];
	    }
	}
	export class Status {
	    connected: boolean;
	    project: string;
	    width: number;
	    height: number;
	    fps: number;
	    duration: number;
	    clips: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.project = source["project"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.fps = source["fps"];
	        this.duration = source["duration"];
	        this.clips = source["clips"];
	        this.error = source["error"];
	    }
	}

}

