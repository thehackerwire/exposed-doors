export namespace scanner {
	
	export class Finding {
	    severity: string;
	    title: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new Finding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.severity = source["severity"];
	        this.title = source["title"];
	        this.detail = source["detail"];
	    }
	}
	export class FirewallProfile {
	    name: string;
	    state: string;
	    policy: string;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FirewallProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.state = source["state"];
	        this.policy = source["policy"];
	        this.enabled = source["enabled"];
	    }
	}
	export class FirewallStatus {
	    name: string;
	    state: string;
	    blockAll: boolean;
	    stealth: boolean;
	    hasStealth: boolean;
	    allowedApps: number;
	    blockedApps: number;
	    profiles: FirewallProfile[];
	    details: string[];
	    raw: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new FirewallStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.state = source["state"];
	        this.blockAll = source["blockAll"];
	        this.stealth = source["stealth"];
	        this.hasStealth = source["hasStealth"];
	        this.allowedApps = source["allowedApps"];
	        this.blockedApps = source["blockedApps"];
	        this.profiles = this.convertValues(source["profiles"], FirewallProfile);
	        this.details = source["details"];
	        this.raw = source["raw"];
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
	export class HostInfo {
	    hostname: string;
	    platform: string;
	    os: string;
	    kernel: string;
	    arch: string;
	    uptime: string;
	    user: string;
	    isAdmin: boolean;
	    ipv4: string[];
	    ipv6: string[];
	
	    static createFrom(source: any = {}) {
	        return new HostInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hostname = source["hostname"];
	        this.platform = source["platform"];
	        this.os = source["os"];
	        this.kernel = source["kernel"];
	        this.arch = source["arch"];
	        this.uptime = source["uptime"];
	        this.user = source["user"];
	        this.isAdmin = source["isAdmin"];
	        this.ipv4 = source["ipv4"];
	        this.ipv6 = source["ipv6"];
	    }
	}
	export class InterfaceInfo {
	    name: string;
	    mac: string;
	    ips: string[];
	    up: boolean;
	    loopback: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InterfaceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.mac = source["mac"];
	        this.ips = source["ips"];
	        this.up = source["up"];
	        this.loopback = source["loopback"];
	    }
	}
	export class Listener {
	    proto: string;
	    addr: string;
	    port: number;
	    pid: number;
	    process: string;
	    path: string;
	    cmdline: string;
	    user: string;
	    exposure: string;
	    service: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new Listener(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.proto = source["proto"];
	        this.addr = source["addr"];
	        this.port = source["port"];
	        this.pid = source["pid"];
	        this.process = source["process"];
	        this.path = source["path"];
	        this.cmdline = source["cmdline"];
	        this.user = source["user"];
	        this.exposure = source["exposure"];
	        this.service = source["service"];
	        this.note = source["note"];
	    }
	}
	export class Options {
	    includeLoopback: boolean;
	    includeIpv6: boolean;
	    includeKernel: boolean;
	    checkFirewall: boolean;
	    checkShares: boolean;
	    checkUpnp: boolean;
	    checkResources: boolean;
	    upnpTimeoutMs: number;
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.includeLoopback = source["includeLoopback"];
	        this.includeIpv6 = source["includeIpv6"];
	        this.includeKernel = source["includeKernel"];
	        this.checkFirewall = source["checkFirewall"];
	        this.checkShares = source["checkShares"];
	        this.checkUpnp = source["checkUpnp"];
	        this.checkResources = source["checkResources"];
	        this.upnpTimeoutMs = source["upnpTimeoutMs"];
	    }
	}
	export class ResourceUsage {
	    cpuPercent: number;
	    memUsed: number;
	    memTotal: number;
	    memPercent: number;
	    diskPath: string;
	    diskUsed: number;
	    diskTotal: number;
	    diskPercent: number;
	
	    static createFrom(source: any = {}) {
	        return new ResourceUsage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpuPercent = source["cpuPercent"];
	        this.memUsed = source["memUsed"];
	        this.memTotal = source["memTotal"];
	        this.memPercent = source["memPercent"];
	        this.diskPath = source["diskPath"];
	        this.diskUsed = source["diskUsed"];
	        this.diskTotal = source["diskTotal"];
	        this.diskPercent = source["diskPercent"];
	    }
	}
	export class UPnPDevice {
	    usn: string;
	    st: string;
	    location: string;
	    server: string;
	    friendlyName: string;
	    from: string;
	
	    static createFrom(source: any = {}) {
	        return new UPnPDevice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.usn = source["usn"];
	        this.st = source["st"];
	        this.location = source["location"];
	        this.server = source["server"];
	        this.friendlyName = source["friendlyName"];
	        this.from = source["from"];
	    }
	}
	export class Share {
	    name: string;
	    path: string;
	    protocol: string;
	    enabled: boolean;
	    guest: boolean;
	    readOnly: boolean;
	    default: boolean;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new Share(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.protocol = source["protocol"];
	        this.enabled = source["enabled"];
	        this.guest = source["guest"];
	        this.readOnly = source["readOnly"];
	        this.default = source["default"];
	        this.note = source["note"];
	    }
	}
	export class Report {
	    version: string;
	    // Go type: time
	    timestamp: any;
	    durationMs: number;
	    elevated: boolean;
	    options: Options;
	    host: HostInfo;
	    exposure: number;
	    grade: string;
	    exposedCount: number;
	    loopbackCount: number;
	    hiddenLoopback: number;
	    tcpSystemCount: number;
	    tcpAttributed: number;
	    listeners: Listener[];
	    interfaces: InterfaceInfo[];
	    firewall?: FirewallStatus;
	    shares: Share[];
	    upnp: UPnPDevice[];
	    resources?: ResourceUsage;
	    findings: Finding[];
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.durationMs = source["durationMs"];
	        this.elevated = source["elevated"];
	        this.options = this.convertValues(source["options"], Options);
	        this.host = this.convertValues(source["host"], HostInfo);
	        this.exposure = source["exposure"];
	        this.grade = source["grade"];
	        this.exposedCount = source["exposedCount"];
	        this.loopbackCount = source["loopbackCount"];
	        this.hiddenLoopback = source["hiddenLoopback"];
	        this.tcpSystemCount = source["tcpSystemCount"];
	        this.tcpAttributed = source["tcpAttributed"];
	        this.listeners = this.convertValues(source["listeners"], Listener);
	        this.interfaces = this.convertValues(source["interfaces"], InterfaceInfo);
	        this.firewall = this.convertValues(source["firewall"], FirewallStatus);
	        this.shares = this.convertValues(source["shares"], Share);
	        this.upnp = this.convertValues(source["upnp"], UPnPDevice);
	        this.resources = this.convertValues(source["resources"], ResourceUsage);
	        this.findings = this.convertValues(source["findings"], Finding);
	        this.errors = source["errors"];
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
	    theme: string;
	    options: scanner.Options;
	    autoRefreshSec: number;
	    lastExportDir: string;
	    showConsole: boolean;
	    windowWidth: number;
	    windowHeight: number;
	    windowMaximised: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.options = this.convertValues(source["options"], scanner.Options);
	        this.autoRefreshSec = source["autoRefreshSec"];
	        this.lastExportDir = source["lastExportDir"];
	        this.showConsole = source["showConsole"];
	        this.windowWidth = source["windowWidth"];
	        this.windowHeight = source["windowHeight"];
	        this.windowMaximised = source["windowMaximised"];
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

