export namespace main {
	
	export class EquipmentConfig {
	    receiver: string;
	    antenna: string;
	
	    static createFrom(source: any = {}) {
	        return new EquipmentConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.receiver = source["receiver"];
	        this.antenna = source["antenna"];
	    }
	}
	export class PropagationConfig {
	    greylineWidth: number;
	
	    static createFrom(source: any = {}) {
	        return new PropagationConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.greylineWidth = source["greylineWidth"];
	    }
	}
	export class LocationConfig {
	    description: string;
	    latitude: string;
	    longitude: string;
	
	    static createFrom(source: any = {}) {
	        return new LocationConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.description = source["description"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	    }
	}
	export class RigControlConfig {
	    host: string;
	    port: number;
	    pollingInterval: number;
	    reconnectionAttempts: number;
	    reconnectionInterval: number;
	
	    static createFrom(source: any = {}) {
	        return new RigControlConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.port = source["port"];
	        this.pollingInterval = source["pollingInterval"];
	        this.reconnectionAttempts = source["reconnectionAttempts"];
	        this.reconnectionInterval = source["reconnectionInterval"];
	    }
	}
	export class Config {
	    rigControl: RigControlConfig;
	    location: LocationConfig;
	    propagation: PropagationConfig;
	    equipment: EquipmentConfig;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rigControl = this.convertValues(source["rigControl"], RigControlConfig);
	        this.location = this.convertValues(source["location"], LocationConfig);
	        this.propagation = this.convertValues(source["propagation"], PropagationConfig);
	        this.equipment = this.convertValues(source["equipment"], EquipmentConfig);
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
	
	export class FCCStation {
	    khz: string;
	    country: string;
	    station: string;
	    city: string;
	    state: string;
	    dayPower: string;
	    nightPower: string;
	    latitude: number;
	    longitude: number;
	    distance: number;
	    bearing: number;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new FCCStation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.khz = source["khz"];
	        this.country = source["country"];
	        this.station = source["station"];
	        this.city = source["city"];
	        this.state = source["state"];
	        this.dayPower = source["dayPower"];
	        this.nightPower = source["nightPower"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	        this.distance = source["distance"];
	        this.bearing = source["bearing"];
	        this.status = source["status"];
	    }
	}
	
	export class Logging {
	    id: number;
	    callSign: string;
	    frequency: string;
	    city: string;
	    state: string;
	    country: string;
	    dateHeard: string;
	    timeHeard: string;
	    notes: string;
	    latitude: string;
	    longitude: string;
	    distance: string;
	    bearing: string;
	    sunrise: string;
	    sunset: string;
	
	    static createFrom(source: any = {}) {
	        return new Logging(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.callSign = source["callSign"];
	        this.frequency = source["frequency"];
	        this.city = source["city"];
	        this.state = source["state"];
	        this.country = source["country"];
	        this.dateHeard = source["dateHeard"];
	        this.timeHeard = source["timeHeard"];
	        this.notes = source["notes"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	        this.distance = source["distance"];
	        this.bearing = source["bearing"];
	        this.sunrise = source["sunrise"];
	        this.sunset = source["sunset"];
	    }
	}
	

}

