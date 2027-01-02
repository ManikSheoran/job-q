# job-q

`job-q` is a Go job queue. The current version runs an HTTP server, an in-memory FIFO queue, and one worker in a single process. The sample worker logs the ID of each job it handles.

## Run the demo with Docker

From the repository root, with Docker running:

```sh
docker build -t job-q .
docker run -d --name job-q-demo -p 127.0.0.1:18080:8080 job-q
```

Submit a job with `curl`:

```sh
curl -i http://127.0.0.1:18080/jobs \
  -H 'Content-Type: application/json' \
  -d '{"message":"hello"}'
```

Or submit the same job with HTTPie:

```sh
http POST http://127.0.0.1:18080/jobs message=hello
```

Expect `202 Accepted` and a JSON response with an `id` and the submitted `message`. Run `docker logs job-q-demo` and look for a `job handled` entry whose `job_id` matches the response.

Stop the service, check its final logs, and remove the stopped container:

```sh
docker stop job-q-demo
docker logs job-q-demo
docker rm job-q-demo
```

On graceful shutdown, the service stops accepting HTTP requests, closes the queue, and waits for the worker to finish accepted jobs. The final log line is `All workers finished. Exiting cleanly.` Pending jobs live in memory and can be lost if the process exits unexpectedly.

## Run the tests

Use the Go version in [go.mod](go.mod) and run these commands from the repository root:

```sh
go test ./...
go test -race ./...
```
