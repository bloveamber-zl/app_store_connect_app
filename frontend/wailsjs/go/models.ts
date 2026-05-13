export namespace appsvc {
	
	export class AuthResult {
	    status: string;
	    appName?: string;
	    appIdMasked?: string;
	    bundleId?: string;
	    log?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AuthResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.appName = source["appName"];
	        this.appIdMasked = source["appIdMasked"];
	        this.bundleId = source["bundleId"];
	        this.log = source["log"];
	        this.error = source["error"];
	    }
	}
	export class BootstrapData {
	    firstRun: boolean;
	    settings: settings.Settings;
	    projects: project.Project[];
	
	    static createFrom(source: any = {}) {
	        return new BootstrapData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.firstRun = source["firstRun"];
	        this.settings = this.convertValues(source["settings"], settings.Settings);
	        this.projects = this.convertValues(source["projects"], project.Project);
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
	export class ProjectConfig {
	    ascConfigPath?: string;
	    ascKeyID: string;
	    ascIssuerID: string;
	    ascPrivateKey: string;
	    ascAppID: string;
	    ascBypassKeychain?: string;
	    ascDefaultOutput?: string;
	    unknownLines?: string[];
	    hasPrivateKey: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProjectConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ascConfigPath = source["ascConfigPath"];
	        this.ascKeyID = source["ascKeyID"];
	        this.ascIssuerID = source["ascIssuerID"];
	        this.ascPrivateKey = source["ascPrivateKey"];
	        this.ascAppID = source["ascAppID"];
	        this.ascBypassKeychain = source["ascBypassKeychain"];
	        this.ascDefaultOutput = source["ascDefaultOutput"];
	        this.unknownLines = source["unknownLines"];
	        this.hasPrivateKey = source["hasPrivateKey"];
	    }
	}
	export class UploadRecordsResult {
	    rawJson: string;
	    log: string;
	
	    static createFrom(source: any = {}) {
	        return new UploadRecordsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rawJson = source["rawJson"];
	        this.log = source["log"];
	    }
	}
	export class UploadRequest {
	    projectName: string;
	    ipaPath: string;
	    version?: string;
	    buildNumber?: string;
	
	    static createFrom(source: any = {}) {
	        return new UploadRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectName = source["projectName"];
	        this.ipaPath = source["ipaPath"];
	        this.version = source["version"];
	        this.buildNumber = source["buildNumber"];
	    }
	}
	export class UploadStartResult {
	    status: string;
	    logPath: string;
	    log: string;
	    ascResult: ascbin.Result;
	    history: history.Record;
	
	    static createFrom(source: any = {}) {
	        return new UploadStartResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.logPath = source["logPath"];
	        this.log = source["log"];
	        this.ascResult = this.convertValues(source["ascResult"], ascbin.Result);
	        this.history = this.convertValues(source["history"], history.Record);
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

export namespace ascbin {
	
	export class Result {
	    exitCode: number;
	    stdout: string;
	    stderr: string;
	    log: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exitCode = source["exitCode"];
	        this.stdout = source["stdout"];
	        this.stderr = source["stderr"];
	        this.log = source["log"];
	    }
	}

}

export namespace history {
	
	export class Record {
	    projectName: string;
	    appIdMasked: string;
	    ipaFileName: string;
	    ipaVersion: string;
	    ipaBuild: string;
	    status: string;
	    logPath: string;
	    ascExitCode: number;
	    errorSummary: string;
	
	    static createFrom(source: any = {}) {
	        return new Record(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectName = source["projectName"];
	        this.appIdMasked = source["appIdMasked"];
	        this.ipaFileName = source["ipaFileName"];
	        this.ipaVersion = source["ipaVersion"];
	        this.ipaBuild = source["ipaBuild"];
	        this.status = source["status"];
	        this.logPath = source["logPath"];
	        this.ascExitCode = source["ascExitCode"];
	        this.errorSummary = source["errorSummary"];
	    }
	}

}

export namespace ipa {
	
	export class Info {
	    path: string;
	    relativePath: string;
	    fileName: string;
	    bundleId: string;
	    version: string;
	    buildNumber: string;
	    sizeBytes: number;
	    modifiedAt: string;
	    parseError?: string;
	    isSymlink: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.relativePath = source["relativePath"];
	        this.fileName = source["fileName"];
	        this.bundleId = source["bundleId"];
	        this.version = source["version"];
	        this.buildNumber = source["buildNumber"];
	        this.sizeBytes = source["sizeBytes"];
	        this.modifiedAt = source["modifiedAt"];
	        this.parseError = source["parseError"];
	        this.isSymlink = source["isSymlink"];
	    }
	}

}

export namespace permissions {
	
	export class Item {
	    path: string;
	    mode: string;
	    wanted: string;
	    issue?: string;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.mode = source["mode"];
	        this.wanted = source["wanted"];
	        this.issue = source["issue"];
	    }
	}
	export class Result {
	    status: string;
	    items: Item[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.items = this.convertValues(source["items"], Item);
	        this.error = source["error"];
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

export namespace project {
	
	export class Project {
	    name: string;
	    path: string;
	    status: string;
	    appIdMasked?: string;
	    keyIdMasked?: string;
	    permissionSummary: permissions.Result;
	    configError?: string;
	
	    static createFrom(source: any = {}) {
	        return new Project(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.status = source["status"];
	        this.appIdMasked = source["appIdMasked"];
	        this.keyIdMasked = source["keyIdMasked"];
	        this.permissionSummary = this.convertValues(source["permissionSummary"], permissions.Result);
	        this.configError = source["configError"];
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

export namespace settings {
	
	export class Settings {
	    workspaceRoot: string;
	    ascBinaryPath: string;
	    lastSelectedProject?: string;
	    theme: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspaceRoot = source["workspaceRoot"];
	        this.ascBinaryPath = source["ascBinaryPath"];
	        this.lastSelectedProject = source["lastSelectedProject"];
	        this.theme = source["theme"];
	    }
	}

}

