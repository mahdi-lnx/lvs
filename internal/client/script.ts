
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
 * Determines the type of a potential dependency 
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
 * Checks whether a changed file and a resource url share
 * the same origin and pathname, ignoring query parameters
 * and fragments
 */
const matchesResourcePath = (file: string, resource: string) => {
    const fileUrl = new URL(file, location.origin);
    const resourceUrl = new URL(resource);

    return fileUrl.origin === resourceUrl.origin && fileUrl.pathname === resourceUrl.pathname;
};

/**
 * Checks whether the file matches a script referenced by the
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

const handleSseData = (files: SseData["files"]) => {
    let documentUrl = new URL(document.URL);

    if(documentUrl.pathname.endsWith("/")){
        documentUrl.pathname += "index.html"
    }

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

        //TODO: handle css dependency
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

