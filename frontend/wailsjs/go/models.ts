export namespace analysis {
	
	export class Category {
	    id: string;
	    label: string;
	    count: number;
	    percentage: number;
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.count = source["count"];
	        this.percentage = source["percentage"];
	    }
	}
	export class ChartSelection {
	    kind: string;
	    categoryId: string;
	    label?: string;
	
	    static createFrom(source: any = {}) {
	        return new ChartSelection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.categoryId = source["categoryId"];
	        this.label = source["label"];
	    }
	}
	export class Distribution {
	    kind: string;
	    categories: Category[];
	    unknownId: string;
	    unknownCount: number;
	    denominator: number;
	
	    static createFrom(source: any = {}) {
	        return new Distribution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.categories = this.convertValues(source["categories"], Category);
	        this.unknownId = source["unknownId"];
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
	export class FilteredView {
	    revision: string;
	    chartKind: string;
	    categoryId: string;
	    matchingCount: number;
	    totalCount: number;
	    distributions: Distribution[];
	
	    static createFrom(source: any = {}) {
	        return new FilteredView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revision = source["revision"];
	        this.chartKind = source["chartKind"];
	        this.categoryId = source["categoryId"];
	        this.matchingCount = source["matchingCount"];
	        this.totalCount = source["totalCount"];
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
	export class RatingSelection {
	    mode: string;
	    stars?: number;
	
	    static createFrom(source: any = {}) {
	        return new RatingSelection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.stars = source["stars"];
	    }
	}
	export class RatingView {
	    revision: string;
	    rating: RatingSelection;
	    chart?: ChartSelection;
	    totalCount: number;
	    ratingCount: number;
	    matchingCount: number;
	    invalidRatingCount: number;
	    distributions: Distribution[];
	
	    static createFrom(source: any = {}) {
	        return new RatingView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revision = source["revision"];
	        this.rating = this.convertValues(source["rating"], RatingSelection);
	        this.chart = this.convertValues(source["chart"], ChartSelection);
	        this.totalCount = source["totalCount"];
	        this.ratingCount = source["ratingCount"];
	        this.matchingCount = source["matchingCount"];
	        this.invalidRatingCount = source["invalidRatingCount"];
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
	export class Result {
	    revision: string;
	    selectedFolder: string;
	    status: string;
	    inspectedCount: number;
	    issues: Issue[];
	    distributions: Distribution[];
	    view: RatingView;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revision = source["revision"];
	        this.selectedFolder = source["selectedFolder"];
	        this.status = source["status"];
	        this.inspectedCount = source["inspectedCount"];
	        this.issues = this.convertValues(source["issues"], Issue);
	        this.distributions = this.convertValues(source["distributions"], Distribution);
	        this.view = this.convertValues(source["view"], RatingView);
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

