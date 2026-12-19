
(() => {
    //TODO: complete this script

    if (!(EventSource in window)){
        console.log("The EventSource api is not supported by this browser version. Upgrade to a newer version");
        return;
    }

    const eventSource = new EventSource("/_lvs/sse"); // establish a connection with the sse endpoint

    eventSource.addEventListener("message", (event) => {
        //TODO: complete this function

        // when a file changes the server will send us the name of the
        // file. It is our responsiblity to figure out if the file is related
        // to the current html document

        const { fileName } = JSON.parse(event.data);
    });

    eventSource.addEventListener("error", (event) => {
        console.error("sse client encountered an error")
    });
})()

