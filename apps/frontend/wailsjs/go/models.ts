export namespace main {
	
	export class ChangeNote {
	    version: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new ChangeNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.text = source["text"];
	    }
	}
	export class PluginInfo {
	    name: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new PluginInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.reason = source["reason"];
	    }
	}
	export class ServerLink {
	    name: string;
	    address: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerLink(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	    }
	}
	export class Settings {
	    ram: string;
	    viaVersion: boolean;
	    viaBackwards: boolean;
	    relay: boolean;
	    viewDistance: number;
	    simulationDistance: number;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ram = source["ram"];
	        this.viaVersion = source["viaVersion"];
	        this.viaBackwards = source["viaBackwards"];
	        this.relay = source["relay"];
	        this.viewDistance = source["viewDistance"];
	        this.simulationDistance = source["simulationDistance"];
	    }
	}
	export class Status {
	    name: string;
	    version: string;
	    address: string;
	    servers: ServerLink[];
	    server: string;
	    sync: string;
	    required: string;
	    plugins: PluginInfo[];
	    update: string;
	    changes: ChangeNote[];
	    players: string;
	    note: string;
	    log: string;
	    seed: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.address = source["address"];
	        this.servers = this.convertValues(source["servers"], ServerLink);
	        this.server = source["server"];
	        this.sync = source["sync"];
	        this.required = source["required"];
	        this.plugins = this.convertValues(source["plugins"], PluginInfo);
	        this.update = source["update"];
	        this.changes = this.convertValues(source["changes"], ChangeNote);
	        this.players = source["players"];
	        this.note = source["note"];
	        this.log = source["log"];
	        this.seed = source["seed"];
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

