export namespace models {
	
	export class UICostGroup {
	    name: string;
	    amount: number;
	
	    static createFrom(source: any = {}) {
	        return new UICostGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.amount = source["amount"];
	    }
	}
	export class UICostSummary {
	    currency: string;
	    current?: number;
	    previous?: number;
	    forecast?: number;
	    // Go type: time
	    updatedAt: any;
	    permissionDenied?: boolean;
	    groups: UICostGroup[];
	
	    static createFrom(source: any = {}) {
	        return new UICostSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currency = source["currency"];
	        this.current = source["current"];
	        this.previous = source["previous"];
	        this.forecast = source["forecast"];
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.permissionDenied = source["permissionDenied"];
	        this.groups = this.convertValues(source["groups"], UICostGroup);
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
	export class UIEnvironment {
	    mode: string;
	    state: string;
	    account?: string;
	    subscription?: string;
	    subscriptionId?: string;
	    tenant?: string;
	    azVersion?: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new UIEnvironment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.state = source["state"];
	        this.account = source["account"];
	        this.subscription = source["subscription"];
	        this.subscriptionId = source["subscriptionId"];
	        this.tenant = source["tenant"];
	        this.azVersion = source["azVersion"];
	        this.message = source["message"];
	    }
	}
	export class UIFileEntry {
	    name: string;
	    kind: string;
	    size?: number;
	    modified: string;
	    icon?: string;
	
	    static createFrom(source: any = {}) {
	        return new UIFileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.size = source["size"];
	        this.modified = source["modified"];
	        this.icon = source["icon"];
	    }
	}
	export class UIResourceContext {
	    account: string;
	    tenant: string;
	    subscription: string;
	    subscriptionId: string;
	    resourceGroup: string;
	    resourceId: string;
	    environment: string;
	
	    static createFrom(source: any = {}) {
	        return new UIResourceContext(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = source["account"];
	        this.tenant = source["tenant"];
	        this.subscription = source["subscription"];
	        this.subscriptionId = source["subscriptionId"];
	        this.resourceGroup = source["resourceGroup"];
	        this.resourceId = source["resourceId"];
	        this.environment = source["environment"];
	    }
	}
	export class UIFileListRequest {
	    context: UIResourceContext;
	    side: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new UIFileListRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = this.convertValues(source["context"], UIResourceContext);
	        this.side = source["side"];
	        this.path = source["path"];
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
	export class UILogEntry {
	    time: string;
	    level: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new UILogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.level = source["level"];
	        this.message = source["message"];
	    }
	}
	export class UIMetricPoint {
	    label: string;
	    value: number;
	
	    static createFrom(source: any = {}) {
	        return new UIMetricPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.value = source["value"];
	    }
	}
	export class UIMetricSeries {
	    unit: string;
	    points: UIMetricPoint[];
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new UIMetricSeries(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.unit = source["unit"];
	        this.points = this.convertValues(source["points"], UIMetricPoint);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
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
	export class UIMetricsRequest {
	    context: UIResourceContext;
	    metric: string;
	    range: string;
	
	    static createFrom(source: any = {}) {
	        return new UIMetricsRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = this.convertValues(source["context"], UIResourceContext);
	        this.metric = source["metric"];
	        this.range = source["range"];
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
	export class UIOperationEvent {
	    time: string;
	    message: string;
	    level: string;
	
	    static createFrom(source: any = {}) {
	        return new UIOperationEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.message = source["message"];
	        this.level = source["level"];
	    }
	}
	export class UIOperation {
	    id: string;
	    kind: string;
	    target: string;
	    state: string;
	    progress?: number;
	    currentStep: number;
	    message: string;
	    events: UIOperationEvent[];
	    // Go type: time
	    startedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new UIOperation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.target = source["target"];
	        this.state = source["state"];
	        this.progress = source["progress"];
	        this.currentStep = source["currentStep"];
	        this.message = source["message"];
	        this.events = this.convertValues(source["events"], UIOperationEvent);
	        this.startedAt = this.convertValues(source["startedAt"], null);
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
	
	export class UIOperationRequest {
	    kind: string;
	    context: UIResourceContext;
	    payload?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new UIOperationRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.context = this.convertValues(source["context"], UIResourceContext);
	        this.payload = source["payload"];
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
	export class UIPublicationRequest {
	    context: UIResourceContext;
	    profile: string;
	    projectPath: string;
	    language: string;
	    target: string;
	    buildCommand: string;
	    verify: boolean;
	    verificationPath: string;
	
	    static createFrom(source: any = {}) {
	        return new UIPublicationRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = this.convertValues(source["context"], UIResourceContext);
	        this.profile = source["profile"];
	        this.projectPath = source["projectPath"];
	        this.language = source["language"];
	        this.target = source["target"];
	        this.buildCommand = source["buildCommand"];
	        this.verify = source["verify"];
	        this.verificationPath = source["verificationPath"];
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
	export class UIQueryRequest {
	    context: UIResourceContext;
	    query: string;
	
	    static createFrom(source: any = {}) {
	        return new UIQueryRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.context = this.convertValues(source["context"], UIResourceContext);
	        this.query = source["query"];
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
	export class UIQueryResult {
	    command: string;
	    output: string;
	
	    static createFrom(source: any = {}) {
	        return new UIQueryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.output = source["output"];
	    }
	}
	export class UIResource {
	    id: string;
	    name: string;
	    type: string;
	    family: string;
	    location: string;
	    resourceGroup: string;
	    subscription: string;
	    subscriptionId: string;
	    account: string;
	    tenant: string;
	    state: string;
	    environment: string;
	    url?: string;
	    plan?: string;
	    runtime?: string;
	    tags: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new UIResource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.family = source["family"];
	        this.location = source["location"];
	        this.resourceGroup = source["resourceGroup"];
	        this.subscription = source["subscription"];
	        this.subscriptionId = source["subscriptionId"];
	        this.account = source["account"];
	        this.tenant = source["tenant"];
	        this.state = source["state"];
	        this.environment = source["environment"];
	        this.url = source["url"];
	        this.plan = source["plan"];
	        this.runtime = source["runtime"];
	        this.tags = source["tags"];
	    }
	}

}

