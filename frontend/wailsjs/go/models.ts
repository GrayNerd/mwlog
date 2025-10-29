export namespace main {
	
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

