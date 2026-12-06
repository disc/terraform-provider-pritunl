(function () {
    var timeoutSeconds = 90;
    var deadline = Date.now() + timeoutSeconds * 1000;

    while (true) {
        var result = db.administrators.updateOne(
            {"username": "pritunl"},
            {$set: {auth_api: true, token: "tfacctest_token", secret: "tfacctest_secret"}}
        );
        if (result.matchedCount === 1) {
            printjson(result);
            return;
        }
        if (Date.now() > deadline) {
            print("Timeout: Pritunl administrator not created after " + timeoutSeconds + "s");
            quit(1);
        }
        print("Pritunl administrator not created yet, waiting 2s...");
        sleep(2000);
    }
})();
