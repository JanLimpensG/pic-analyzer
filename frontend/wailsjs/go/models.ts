export namespace analysis {
	
	export class Category {
	    label: string;
	    count: number;
	    percentage: number;
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.count = source["count"];
	        this.percentage = source["percentage"];
	    }
	}
	export class Distribution {
	    kind: string;
	    categories: Category[];
	    unknownCount: number;
	    denominator: number;
	
	    static createFrom(source: any = {}) {
	        return new Distribution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.categories = this.convertValues(source["categories"], Category);
	        this.unknownCount = source["unknownCount"];
	        this.denominator = source["denominator"];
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
	export class Issue {
	    path: string;
	    kind: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Issue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.kind = source["kind"];
	        this.message = source["message"];
	    }
	}
	export class Result {
	    selectedFolder: string;
	    status: string;
	    inspectedCount: number;
	    issues: Issue[];
	    distributions: Distribution[];
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.selectedFolder = source["selectedFolder"];
	        this.status = source["status"];
	        this.inspectedCount = source["inspectedCount"];
	        this.issues = this.convertValues(source["issues"], Issue);
	        this.distributions = this.convertValues(source["distributions"], Distribution);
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

