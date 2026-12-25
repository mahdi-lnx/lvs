
/**
 * SseData represents a batched file-change notification
 * received from the server
 */
type SseData = { 
    // files define root-relative url paths of filepaths
    files: string[];
};

/**
 * DependencyType defines the supported resource types
 * for live-reload dependency detection
 */
type DependencyType = "js" | "css" | "unknown"

/**
 * CSSElement represents a html element that defines or references
 * a stylesheet in the document
 */
type CSSElement = HTMLLinkElement | HTMLStyleElement;

/**
 * getDependencyType determines the type of a potential dependency 
 * based on its url path extension
 */
const getDependencyType = (file: string): DependencyType => {
    if(file.endsWith(".js") || file.endsWith(".mjs")){
        return "js";
    }
    else if(file.endsWith(".css")){
        return "css";
    }
    return "unknown";
};

/**
 * matchesResourcePath checks whether a changed file and a resource url share
 * the same origin and pathname
 *
 * It ignoring query parameters and fragments
 *
 * It returns false if either URL cannot be parsed.
 */
const matchesResourcePath = (file: string, resource: string) => {
    try{
        const fileUrl = new URL(file, location.origin);
        const resourceUrl = new URL(resource);

        return fileUrl.origin === resourceUrl.origin && fileUrl.pathname === resourceUrl.pathname;
    }
    catch(error){
        if(error instanceof TypeError){
            return false;
        }
        throw error;
    }
};

/**
 * isJsDependency checks whether the file matches a script referenced by the
 * current document or a resource recorded by the performance api
 */
const isJsDependency = (file: string): boolean => {
    for(const script of document.scripts){
        // inline scripts have a src of ""
        if(script.src && matchesResourcePath(file, script.src)){
            return true;
        }
    }

    return performance.getEntriesByType("resource").some(resource => matchesResourcePath(file, resource.name));
};

/**
 * dfsOnStyleSheet recursively searches a stylesheet's import rules for the given file
 */
const dfsOnStyleSheet = (file: string, styleSheet: CSSStyleSheet | null): boolean => {
        if(!styleSheet || file.trim() === ""){
            return false;
        }

        let cssRules: CSSRuleList;

        try{
            // this will throw if the styleSheet was as cors resource
            cssRules = styleSheet.cssRules;
        }
        catch(error){
            if(error instanceof DOMException && error.name === "SecurityError"){
                // error likely occured because the styleSheet was a cors resource
                // so we skip stylesheets whose rules cannot be inspected
                return false;
            }

            throw new Error(`lvs failed to inspect ${styleSheet.href} dependencies`, { cause: error, });
        }

        for(const cssRule of cssRules){
            if(cssRule instanceof CSSImportRule){
                if(matchesResourcePath(file, cssRule.href) || dfsOnStyleSheet(file, cssRule.styleSheet)){
                    return true;
                }
            }
        }

        return false;
}

/**
 * isCssDependency checks whether the given file is a direct or indirect
 * css dependency of the current document and returns all affected
 * link and style elements
 *
 * Direct dependencies are detected even if their stylesheets have not
 * loaded successfully
 *
 * Nested imports are searched recursively, while inaccessible stylesheet rules 
 * (e.g, rules from cors stylesheets) are skipped
 */
const isCssDependency = (file: string): { isDependency: true; cssElements: CSSElement[]; } | { isDependency: false; } => {

    const cssElements: CSSElement[] = [];

    const nodes = document.querySelectorAll<CSSElement>(`link[rel~="stylesheet"], style`);

    for(const node of nodes){
        try{
            // check the link's url directly to detect dependencies
            // even when their stylesheets have failed to load
            if(node instanceof HTMLLinkElement && node.href && matchesResourcePath(file, node.href)){
                cssElements.push(node);
            }
            else if(dfsOnStyleSheet(file, node.sheet)){
                cssElements.push(node);
            }
        }
        catch(error){
            console.warn(error);
        }
    }

    if(cssElements.length > 0){
        return {
            isDependency: true,
            cssElements
        };
    }

    return {
        isDependency: false,
    };
};

/**
 * handleSseData processes a batch of changed files, prioritizing full page reloads
 * over stylesheet refreshes
 *
 * Each affected stylesheet is refreshed at most once per batch
 */
const handleSseData = (files: SseData["files"]) => {
    const documentUrl = new URL(document.URL);

    if(documentUrl.pathname.endsWith("/")){
        // note that the server doesnt redirect requests such as / to /index.html

        documentUrl.pathname += "index.html"
    }

    // we use a set here to ensure that each affected stylesheet is reloaded 
    // at most once per batch, even if multiple of its dependencies have changed
    const cssLinkElements = new Set<HTMLLinkElement>(); 

    for(const file of files){
        if(matchesResourcePath(file, documentUrl.toString())){
            location.reload();
            return;
        }

        const type = getDependencyType(file);

        if(type === "unknown"){
            continue;
        }

        if(type === "js" && isJsDependency(file)){
            location.reload();
            return;
        }

        if(type === "css"){
            const result = isCssDependency(file);

            if(result.isDependency){
                for(const cssElement of result.cssElements){
                    if(cssElement instanceof HTMLLinkElement){
                        cssLinkElements.add(cssElement);
                    }
                    else if(cssElement instanceof HTMLStyleElement){
                        location.reload();
                        return;
                    }
                }
            }
            
        }
    }

    // refresh each affected stylesheet using a cache-busting query parameter
    for(const cssLinkElement of cssLinkElements){
        const url = new URL(cssLinkElement.href);

        url.searchParams.set("_lvs", String(Date.now()));
        cssLinkElement.href = url.toString();
    }
};

(() => {
    if (typeof EventSource === "undefined"){
        console.info("The EventSource api is not supported by this browser version. Upgrade to a newer version");
        return;
    }

    const eventSource = new EventSource("/_lvs/sse"); // establish a connection with the sse endpoint

    eventSource.addEventListener("message", (event) => {
        // Each sse notification gives us a batch of changed filepaths.
        // It is the client's responsiblity to figure out if any of filepath is related
        // to the current html document.

        try{
            const { files } = JSON.parse(event.data) as SseData;
            handleSseData(files);
        }
        catch(error){
            console.error(new Error("lvs failed to process file event", { cause: error, }))
        }
    });

    eventSource.addEventListener("error", () => {
        if(eventSource.readyState === eventSource.CONNECTING){
            console.warn("lvs sse connection interrupted; reconnecting...");
        }
        else if(eventSource.readyState === eventSource.CLOSED){
            console.warn("lvs sse connection closed");
        }
        else{
            console.error("lvs sse connection encountered an error");
        }
    });
})()

