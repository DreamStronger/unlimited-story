export namespace model {
	
	export class CustomType {
	    id: string;
	    name: string;
	    byteSize: number;
	    category: string;
	    signed: boolean;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new CustomType(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.byteSize = source["byteSize"];
	        this.category = source["category"];
	        this.signed = source["signed"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class FieldType {
	    category: string;
	    name: string;
	    byteSize: number;
	    isForward: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FieldType(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category = source["category"];
	        this.name = source["name"];
	        this.byteSize = source["byteSize"];
	        this.isForward = source["isForward"];
	    }
	}
	export class FieldDef {
	    name: string;
	    type: FieldType;
	    offset: number;
	    bitOffset: number;
	    bitWidth: number;
	    arraySize: number;
	    isPointer: boolean;
	    nestedRef: string;
	    isAnonymous: boolean;
	    promotedFrom: string;
	
	    static createFrom(source: any = {}) {
	        return new FieldDef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = this.convertValues(source["type"], FieldType);
	        this.offset = source["offset"];
	        this.bitOffset = source["bitOffset"];
	        this.bitWidth = source["bitWidth"];
	        this.arraySize = source["arraySize"];
	        this.isPointer = source["isPointer"];
	        this.nestedRef = source["nestedRef"];
	        this.isAnonymous = source["isAnonymous"];
	        this.promotedFrom = source["promotedFrom"];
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
	export class FieldResult {
	    name: string;
	    type: string;
	    offset: number;
	    byteSize: number;
	    rawHex: string;
	    value: any;
	    bitOffset: number;
	    bitWidth: number;
	    isPointer: boolean;
	    children: FieldResult[];
	    warning: string;
	    promotedFrom: string;
	
	    static createFrom(source: any = {}) {
	        return new FieldResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.offset = source["offset"];
	        this.byteSize = source["byteSize"];
	        this.rawHex = source["rawHex"];
	        this.value = source["value"];
	        this.bitOffset = source["bitOffset"];
	        this.bitWidth = source["bitWidth"];
	        this.isPointer = source["isPointer"];
	        this.children = this.convertValues(source["children"], FieldResult);
	        this.warning = source["warning"];
	        this.promotedFrom = source["promotedFrom"];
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
	
	export class ParseRecord {
	    id: string;
	    structId: string;
	    structName: string;
	    hexInput: string;
	    streamOffset: number;
	    byteOrder: string;
	    alignment: number;
	    result: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ParseRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.structId = source["structId"];
	        this.structName = source["structName"];
	        this.hexInput = source["hexInput"];
	        this.streamOffset = source["streamOffset"];
	        this.byteOrder = source["byteOrder"];
	        this.alignment = source["alignment"];
	        this.result = source["result"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class ParseResult {
	    structName: string;
	    totalBytes: number;
	    warnings: string[];
	    fields: FieldResult[];
	
	    static createFrom(source: any = {}) {
	        return new ParseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.structName = source["structName"];
	        this.totalBytes = source["totalBytes"];
	        this.warnings = source["warnings"];
	        this.fields = this.convertValues(source["fields"], FieldResult);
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
	export class StructDef {
	    id: string;
	    name: string;
	    kind: string;
	    fields: FieldDef[];
	    size: number;
	    alignment: number;
	    source: string;
	    isForwardDeclaration: boolean;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new StructDef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.fields = this.convertValues(source["fields"], FieldDef);
	        this.size = source["size"];
	        this.alignment = source["alignment"];
	        this.source = source["source"];
	        this.isForwardDeclaration = source["isForwardDeclaration"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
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
	export class Typedef {
	    id: string;
	    name: string;
	    targetName: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Typedef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.targetName = source["targetName"];
	        this.createdAt = source["createdAt"];
	    }
	}

}

export namespace service {
	
	export class ParseDeclarationsResult {
	    Structs: model.StructDef[];
	    Typedefs: model.Typedef[];
	
	    static createFrom(source: any = {}) {
	        return new ParseDeclarationsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Structs = this.convertValues(source["Structs"], model.StructDef);
	        this.Typedefs = this.convertValues(source["Typedefs"], model.Typedef);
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

