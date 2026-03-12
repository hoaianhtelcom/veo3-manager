export namespace models {
	
	export class AppSettings {
	    chromePath: string;
	    userDataDir: string;
	    debugPort: number;
	    downloadDir: string;
	    selectorConfigPath: string;
	    aspectRatio: string;
	    outputCount: number;
	    pollInterval: number;
	    pollTimeout: number;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chromePath = source["chromePath"];
	        this.userDataDir = source["userDataDir"];
	        this.debugPort = source["debugPort"];
	        this.downloadDir = source["downloadDir"];
	        this.selectorConfigPath = source["selectorConfigPath"];
	        this.aspectRatio = source["aspectRatio"];
	        this.outputCount = source["outputCount"];
	        this.pollInterval = source["pollInterval"];
	        this.pollTimeout = source["pollTimeout"];
	    }
	}
	export class Task {
	    id: number;
	    prompt: string;
	    negativePrompt: string;
	    status: string;
	    aspectRatio: string;
	    resolution: string;
	    duration: number;
	    outputCount: number;
	    model: string;
	    tags: string;
	    videoPaths: string;
	    mediaIds: string;
	    errorMessage: string;
	    automationStep: string;
	    retryCount: number;
	    createdAt: string;
	    startedAt: string;
	    completedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.prompt = source["prompt"];
	        this.negativePrompt = source["negativePrompt"];
	        this.status = source["status"];
	        this.aspectRatio = source["aspectRatio"];
	        this.resolution = source["resolution"];
	        this.duration = source["duration"];
	        this.outputCount = source["outputCount"];
	        this.model = source["model"];
	        this.tags = source["tags"];
	        this.videoPaths = source["videoPaths"];
	        this.mediaIds = source["mediaIds"];
	        this.errorMessage = source["errorMessage"];
	        this.automationStep = source["automationStep"];
	        this.retryCount = source["retryCount"];
	        this.createdAt = source["createdAt"];
	        this.startedAt = source["startedAt"];
	        this.completedAt = source["completedAt"];
	    }
	}

}

