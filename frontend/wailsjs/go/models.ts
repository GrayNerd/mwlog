export namespace main {
	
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
	    }
	}

}

