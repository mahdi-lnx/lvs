
/**
 * FileData defines the data we recieve from the server
 */
type FileData = {
    // file defines the file path that has changed 
    // 
    // Note that the file path is assumed to be given as a url that is
    // relative to the root dir of the server
    file: string;

    // op defines the operation that was done on the file
    op: "write" | "rename" | "remove" | "create";
};


// Dependency defines a set of dependencies that the
// current html document can have
type Dependency = 
    |
        { 
            isDependency: boolean,
            type: "js";
        }
    |
        {
            isDependency: boolean,
            type: "css";
            link: HTMLLinkElement | null;
        }
    | 
        {
            type: "unknown";
        };


// convertToAbsPath converts a relative filepath (rel to root) to an abs path
const convertToAbsPath = (file: FileData["file"]) => {
    return new URL(file, location.origin).toString();
}

// isJsDependency checks if the given file is a js dependency of the current
// html document
const isJsDependency = (file: FileData["file"]): boolean => {
    const absPath = convertToAbsPath(file);

    // we check if the file is a dependency using the performance api
    // using this method enables us to detect direct and indirect js dependencies 

    const resources = performance.getEntriesByName(absPath, "resource");

    for(const resource of resources){
        if(resource.name === absPath){
            return true;
        }
    }

    return false;
}

// isCssDependency checks if the given file is a css dependency of the current
// html document
const isCssDependency = (file: FileData["file"]): { isDependency: true; link: HTMLLinkElement | null } | { isDependency: false; }=> {
    const absPath = convertToAbsPath(file);

    const styleSheets = document.styleSheets;

    const dfs = (cssRules: CSSRuleList): boolean => {
        for(const cssRule of cssRules){
            if(cssRule instanceof CSSImportRule){
                if(cssRule.href == absPath){
                    return true;
                }

                if(cssRule.styleSheet?.cssRules && dfs(cssRule.styleSheet.cssRules)){
                    return true
                }
            }
        }

        return false
    } 

    for(const styleSheet of styleSheets){
        if(styleSheet.href === absPath || dfs(styleSheet.cssRules)){
            return {
                isDependency: true,
                link: styleSheet.ownerNode instanceof HTMLLinkElement ? styleSheet.ownerNode : null,
            };
        }

    }

    return {
        isDependency: false,
    };
}


// determineDependency determines 
const determineDependency = (file: FileData["file"]): Dependency => {
    let ext = file.split("/").pop() ?? "";
    ext = ext.split(".").pop() ?? "";

    if(ext === "css"){
        const result = isCssDependency(file);

        if(result.isDependency){
            return {
                isDependency: true,
                type: "css",
                link: result.link,
            };
        }
        
        return {
            isDependency: false,
            type: "css",
            link: null,
        };
    }

    else if (ext === "js"){
        if (isJsDependency(file)){
            return {
                isDependency: true,
                type: "js",
            };
        }

        return {
            isDependency: false,
            type: "js",
        };
    }

    return {
        type: "unknown",
    };
} 


(() => {
    //TODO: complete this script

    if (!(window?.EventSource)){
        console.info("The EventSource api is not supported by this browser version. Upgrade to a newer version");
        return;
    }

    const eventSource = new EventSource("/_lvs/sse"); // establish a connection with the sse endpoint

    eventSource.addEventListener("message", (event) => {
        //TODO: complete this function

        // when a file changes the server will send us the name of the
        // file. It is our responsiblity to figure out if the file is related
        // to the current html document

        try{
            const { file, } = JSON.parse(event.data) as FileData;

            const pathname = location.pathname.endsWith("/") ? `${location.pathname}index.html` : location.pathname;

            if(pathname === file){
                // if the file that was changed is the cur html document
                // then we will reload the page regardless of what op was preformed
                location.reload();
                return
            }

            const dependency = determineDependency(file);

            if(dependency.type === "unknown"){
                // we dont support handling the reload for this dependency
                //
                return;
            }

            if(dependency.type == "js" && dependency.isDependency){
                // if the file that was changed was a direct/indirect js dependency then we
                // will reload the page
                location.reload();
                return
            }
            if(dependency.type === "css" && dependency.isDependency){
                // update the href of the ancestor stylesheet of the stylesheet that was changed

                if(dependency.link){
                    const newUrl = new URL(dependency.link.href);
                    newUrl.searchParams.set("_lvs", String(Date.now()));

                    dependency.link.href = newUrl.toString();
                }

                return;
            }

        }
        catch(error){
            console.error(new Error("lvs failed to process file event", { cause: error, }))
        }
    });

    eventSource.addEventListener("error", (event) => {
        console.error("sse client encountered an error")
    });
})()

