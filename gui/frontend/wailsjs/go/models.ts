export namespace main {
	
	export class ComPort {
	    name: string;
	    description: string;
	    isUsb: boolean;
	    vid: string;
	    pid: string;
	
	    static createFrom(source: any = {}) {
	        return new ComPort(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.isUsb = source["isUsb"];
	        this.vid = source["vid"];
	        this.pid = source["pid"];
	    }
	}
	export class ConfigResponse {
	    serviceName: string;
	    comPort: string;
	    baudRate: number;
	    dataBits: number;
	    parity: string;
	    stopBits: number;
	    readTimeoutMs: number;
	    shutdownSignal: string;
	    debounceMs: number;
	    minShutdownIntervalSec: number;
	    logPath: string;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConfigResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serviceName = source["serviceName"];
	        this.comPort = source["comPort"];
	        this.baudRate = source["baudRate"];
	        this.dataBits = source["dataBits"];
	        this.parity = source["parity"];
	        this.stopBits = source["stopBits"];
	        this.readTimeoutMs = source["readTimeoutMs"];
	        this.shutdownSignal = source["shutdownSignal"];
	        this.debounceMs = source["debounceMs"];
	        this.minShutdownIntervalSec = source["minShutdownIntervalSec"];
	        this.logPath = source["logPath"];
	        this.enabled = source["enabled"];
	    }
	}
	export class LogEntry {
	    time: string;
	    level: string;
	    message: string;
	    raw: string;
	
	    static createFrom(source: any = {}) {
	        return new LogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.level = source["level"];
	        this.message = source["message"];
	        this.raw = source["raw"];
	    }
	}
	export class ServiceStatus {
	    name: string;
	    status: string;
	    isInstalled: boolean;
	    isRunning: boolean;
	    uptime: string;
	
	    static createFrom(source: any = {}) {
	        return new ServiceStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.status = source["status"];
	        this.isInstalled = source["isInstalled"];
	        this.isRunning = source["isRunning"];
	        this.uptime = source["uptime"];
	    }
	}

}

