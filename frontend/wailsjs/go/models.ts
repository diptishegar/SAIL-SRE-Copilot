export namespace main {
	
	export class Agent {
	    name: string;
	    path?: string;
	
	    static createFrom(source: any = {}) {
	        return new Agent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}
	export class GranolaStatus {
	    connected: boolean;
	    status: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new GranolaStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.status = source["status"];
	        this.detail = source["detail"];
	    }
	}
	export class Incident {
	    id: string;
	    project: string;
	    repoId: string;
	    model: string;
	    effort: string;
	    threadId: string;
	    pinnedCommit: string;
	    pinnedPath: string;
	
	    static createFrom(source: any = {}) {
	        return new Incident(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.project = source["project"];
	        this.repoId = source["repoId"];
	        this.model = source["model"];
	        this.effort = source["effort"];
	        this.threadId = source["threadId"];
	        this.pinnedCommit = source["pinnedCommit"];
	        this.pinnedPath = source["pinnedPath"];
	    }
	}
	export class SavedMessage {
	    role: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new SavedMessage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.text = source["text"];
	    }
	}
	export class IncidentPage {
	    id: string;
	    title?: string;
	    project: string;
	    repoId: string;
	    pinnedCommit: string;
	    pinnedPath: string;
	    model: string;
	    effort: string;
	    startedAt: string;
	    endedAt?: string;
	    messages: SavedMessage[];
	
	    static createFrom(source: any = {}) {
	        return new IncidentPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.project = source["project"];
	        this.repoId = source["repoId"];
	        this.pinnedCommit = source["pinnedCommit"];
	        this.pinnedPath = source["pinnedPath"];
	        this.model = source["model"];
	        this.effort = source["effort"];
	        this.startedAt = source["startedAt"];
	        this.endedAt = source["endedAt"];
	        this.messages = this.convertValues(source["messages"], SavedMessage);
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
	export class IncidentRecord {
	    id: string;
	    title?: string;
	    project: string;
	    repoId: string;
	    pinnedCommit: string;
	    pinnedPath: string;
	    model: string;
	    effort: string;
	    startedAt: string;
	    endedAt?: string;
	
	    static createFrom(source: any = {}) {
	        return new IncidentRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.project = source["project"];
	        this.repoId = source["repoId"];
	        this.pinnedCommit = source["pinnedCommit"];
	        this.pinnedPath = source["pinnedPath"];
	        this.model = source["model"];
	        this.effort = source["effort"];
	        this.startedAt = source["startedAt"];
	        this.endedAt = source["endedAt"];
	    }
	}
	export class Model {
	    id: string;
	    displayName: string;
	    reasoningLevels: string[];
	    isDefault: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Model(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.displayName = source["displayName"];
	        this.reasoningLevels = source["reasoningLevels"];
	        this.isDefault = source["isDefault"];
	    }
	}
	export class Profile {
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	    }
	}
	export class ReplaySegment {
	    index: number;
	    total: number;
	    text: string;
	    timestamp?: string;
	    speaker?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReplaySegment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.total = source["total"];
	        this.text = source["text"];
	        this.timestamp = source["timestamp"];
	        this.speaker = source["speaker"];
	    }
	}
	export class ReplayState {
	    active: boolean;
	    total: number;
	    next: number;
	    pending: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ReplayState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.total = source["total"];
	        this.next = source["next"];
	        this.pending = source["pending"];
	    }
	}
	export class Repository {
	    id: string;
	    path: string;
	    name: string;
	    branch: string;
	    commit: string;
	    status: string;
	    sourcePath?: string;
	
	    static createFrom(source: any = {}) {
	        return new Repository(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.path = source["path"];
	        this.name = source["name"];
	        this.branch = source["branch"];
	        this.commit = source["commit"];
	        this.status = source["status"];
	        this.sourcePath = source["sourcePath"];
	    }
	}
	
	export class State {
	    repositories: Repository[];
	    profiles: Profile[];
	    agents: Agent[];
	    defaultAgent: string;
	    selectedRepository: string;
	    models: Model[];
	    granola: GranolaStatus;
	    activeIncident?: Incident;
	    codexStatus: string;
	    history: IncidentRecord[];
	    replay: ReplayState;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repositories = this.convertValues(source["repositories"], Repository);
	        this.profiles = this.convertValues(source["profiles"], Profile);
	        this.agents = this.convertValues(source["agents"], Agent);
	        this.defaultAgent = source["defaultAgent"];
	        this.selectedRepository = source["selectedRepository"];
	        this.models = this.convertValues(source["models"], Model);
	        this.granola = this.convertValues(source["granola"], GranolaStatus);
	        this.activeIncident = this.convertValues(source["activeIncident"], Incident);
	        this.codexStatus = source["codexStatus"];
	        this.history = this.convertValues(source["history"], IncidentRecord);
	        this.replay = this.convertValues(source["replay"], ReplayState);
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

