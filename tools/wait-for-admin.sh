#!/usr/bin/env bash
# Wait for Pritunl to create the default administrator document

CONTAINER=${1:-tf_pritunl_acc_test}
TIMEOUT=${2:-60}
INTERVAL=5

echo "Waiting for Pritunl administrator in container '$CONTAINER'..."

elapsed=0
while [ $elapsed -lt $TIMEOUT ]; do
    if docker exec "$CONTAINER" mongo pritunl --quiet --eval 'db.administrators.countDocuments({username: "pritunl"})' 2>/dev/null | grep -q '^1$'; then
        echo "Pritunl administrator is ready after ${elapsed}s"
        exit 0
    fi
    echo "Attempt $((elapsed / INTERVAL + 1)): administrator not ready, waiting ${INTERVAL}s..."
    sleep $INTERVAL
    elapsed=$((elapsed + INTERVAL))
done

echo "Timeout: Pritunl administrator not ready after ${TIMEOUT}s"
exit 1
