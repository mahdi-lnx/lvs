
/**
 * FileData defines the data we recieve from the server
 */
type FileData = {
    // file defines the file path that has changed 
    file: string;

    // op defines the operation that was done on the file
    op: "TODO";
};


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
            const { file, op } = JSON.parse(event.data) as FileData;
            console.log(file, op)
        }
        catch(error){
            if(error instanceof SyntaxError){
                console.error(new Error("did not get json data from the server", { cause: error, }))
            }
        }
    });

    eventSource.addEventListener("error", (event) => {
        console.error("sse client encountered an error")
    });
})()

