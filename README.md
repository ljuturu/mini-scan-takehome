# Mini-Scan

* Currently, the code pulls the pubsub messages, looks for an existing DB record that matches the Ip/Port/Service from the message, and updates the DB record if the message has latest timestamp. If no DB record is found, it inserts the message as a new record in the `Scans` PG table.

* Two new containers have been created in the docker-compose - `processor` for processing the pubsub messages, and a `postgres_db` container that creates a DB with specified .env variables

* db_conf dir is setup that contains *.sql files which can be directly imported into the PG DB while creating the DB for the first time. If the existing .sql file is modified or new .sql files are added, DB needs to be wiped out and start fresh for the sql file changes to take effect. `docker-compose down --volumes` would remove the volumes, containers, networks etc, and `docker-compose up` would bring the db up with the latest changes - This is only for the dev phase of application. Once, the app is prod ready, migrations (ex: flyway) can be used for future updates.

* PostgreSQL DB is chosen over sqlite for horizontal scaling, high availability, concurrency, and replication purposes over other traditional databases.

* Navigate to the project dir, and run `docker-compose up` for the application to start.

* `docker ps` will show the container id for the postgres container. Use `docker exec -it <container_id> /bin/bash` to exec into the container. Run `psql -U $POSTGRES_USER -d $POSTGRES_DB` to connect to the `test_database`. Password is not needed as it is for connecting to the local database.

* `\d scans` describes the PG table `scans`. `select * from scans limit 5;` shows the top 5 records of the table

### Tests:

Navigate to the pkg/service dir, and run -
`go test -v`

### ToDo:
- Update the code to handle race conditions with DB writes, concurrent transactions, large number of reads etc
- Update the code structure to make it easy to switch to a different data store
- Update the code to be more modularized so better unit tests can be written
- Update the code to accommodate REST to gRPC etc transport layer protocol changes

---

Hello!

As you've heard by now, Censys scans the internet at an incredible scale. Processing the results necessitates scaling horizontally across thousands of machines. One key aspect of our architecture is the use of distributed queues to pass data between machines.

---

The `docker-compose.yml` file sets up a toy example of a scanner. It spins up a Google Pub/Sub emulator, creates a topic and subscription, and publishes scan results to the topic. It can be run via `docker compose up`.

Your job is to build the data processing side. It should:

1. Pull scan results from the subscription `scan-sub`.
2. Maintain an up-to-date record of each unique `(ip, port, service)`. This should contain when the service was last scanned and a string containing the service's response.

> **_NOTE_**
> The scanner can publish data in two formats, shown below. In both of the following examples, the service response should be stored as: `"hello world"`.
>
> ```javascript
> {
>   // ...
>   "data_version": 1,
>   "data": {
>     "response_bytes_utf8": "aGVsbG8gd29ybGQ="
>   }
> }
>
> {
>   // ...
>   "data_version": 2,
>   "data": {
>     "response_str": "hello world"
>   }
> }
> ```

Your processing application should be able to be scaled horizontally, but this isn't something you need to actually do. The processing application should use `at-least-once` semantics where ever applicable.

You may write this in any languages you choose, but Go would be preferred.

You may use any data store of your choosing, with `sqlite` being one example. Like our own code, we expect the code structure to make it easy to switch data stores.

Please note that Google Pub/Sub is best effort ordering and we want to keep the latest scan. While the example scanner does not publish scans at a rate where this would be an issue, we expect the application to be able to handle extreme out of orderness. Consider what would happen if the application received a scan that is 24 hours old.

cmd/scanner/main.go should not be modified

---
