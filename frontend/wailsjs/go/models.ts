export namespace main {
	
	export class Config {
	    // Go type: struct { Host string "json:\"host\""; Port int "json:\"port\""; PollingInterval int "json:\"pollingInterval\""; ReconnectionAttempts int "json:\"reconnectionAttempts\""; ReconnectionInterval int "json:\"reconnectionInterval\"" }
	    rigControl: any;
	    // Go type: struct { Description string "json:\"description\""; Latitude string "json:\"latitude\""; Longitude string "json:\"longitude\"" }
	    location: any;
	    // Go type: struct { GreylineWidth int "json:\"greylineWidth\"" }
	    propagation: any;
	    // Go type: struct { Receiver string "json:\"receiver\""; Antenna string "json:\"antenna\"" }
	    equipment: any;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rigControl = this.convertValues(source["rigControl"], Object);
	        this.location = this.convertValues(source["location"], Object);
	        this.propagation = this.convertValues(source["propagation"], Object);
	        this.equipment = this.convertValues(source["equipment"], Object);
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

