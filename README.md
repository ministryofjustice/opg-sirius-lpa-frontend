# opg-sirius-lpa-frontend

[![codecov](https://codecov.io/gh/ministryofjustice/opg-sirius-lpa-frontend/branch/main/graph/badge.svg?token=BFGR5FBQ0T)](https://codecov.io/gh/ministryofjustice/opg-sirius-lpa-frontend)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/ministryofjustice/opg-sirius-lpa-frontend)](https://pkg.go.dev/github.com/ministryofjustice/opg-sirius-lpa-frontend)

Frontend forms for Sirius.

## Quick start

### Major dependencies

- [Go](https://golang.org/) (>= 1.17)
- [Pact](https://github.com/pact-foundation/pact-ruby-standalone) (>= 1.88.82)
- [docker-compose](https://docs.docker.com/compose/install/) (>= 1.29.2)
- [Node](https://nodejs.org/en/) (>= 14.15.1)

### Running the application

#### 1. Developer mode with "latest" image

To **run the application in developer mode** locally, first start Sirius with the
usual `make dev-up` (in the opg-sirius project root directory).

Run the server from the opg-sirius-lpa-frontend project root with:

```
make dev
```

If the image does not exist, it will be built on demand. (Although the image has a name
that looks like it belongs in ECR, the existence of the `build` property on the lpa-frontend
service in the docker-compose.yml file will mean it's actually built locally. Consider this
name a historical remnant.)

The application should be running at http://localhost:8888/ and using the running Sirius
at http://localhost:8080 for authentication and API requests. It can be stopped with Ctrl-C.

This command continually watches for changes inside the directories under `web/assets`
(see below). Any changes you make to JavaScript or SASS files will be reflected in the
running application (after a page refresh). It also runs [Air](https://github.com/air-verse/air)
to rebuild the Go binary whenever the Go source and templates are changed.

The dev environment build step is different from the production build, so if you need to
rebuild the dev env, you can run the following:

```
make build-dev
```

#### 2. Developer mode with locally-compiled binary

The application can also be **run without docker**. Start Sirius with `make dev-up` (as above).

Then do:

```
npm ci && npm run build
npm run watch & SIRIUS_PUBLIC_URL=http://localhost:8080 SIRIUS_URL=http://localhost:8080 PORT=8888 go run main.go
```

Again, Ctrl-C stops the application.

Note that this runs the application using a binary compiled by your local Go installation.
Like the previous mode, any changes to JS or SASS files are reflected in the running application.

The plus side of this mode is that you can very quickly recompile and restart the server; this
makes it most useful when working on server side code. The only (very small) downside is that
you have to have a working Go environment locally.

#### 3. Test mode with mock Sirius and no hot reload

To run the frontend server with a mock Sirius API:

```
make up
```

This mode is used for Cypress tests. It is the least useful for a developer, as it is
slow and points the frontend at a mock Sirius API containing canned data.
It cannot be used to modify data through the UI, and can only show how canned responses
would look in the UI.

It can occasionally be necessary to start the application in this mode when debugging the Cypress
tests. Otherwise, use one of the other modes above.

#### Note on the Sirius mock

The Sirius mock server is started for all three modes, but ignored by all except the third mode,
just in case you were wondering.

### Testing

#### Unit tests

```
make unit-test
```

#### E2E tests (Cypress)

You can run the end-to-end tests locally with Cypress. This will start a copy
of the service with a mock backend so that you don't need to start all of the
Sirius backend and can get reliable responses.

```
make cypress
```

To run tests with the Cypress test runner, start a copy of the service with a
mock backend and start cypress.

```
make up
npm run cypress open
```

If you get an error message No version of Cypress is installed in:..... try running this command

```
npm ci cypress
```

### Diagnosing document list performance

With `TRACING_ENABLED=1` and an OTLP gRPC collector listening on port 4317,
inspect the document-list request trace. The `document-list.load-page-data`
span includes the existing Sirius HTTP client spans; compare their durations to
find slow backend calls. The `document-list.sort` and `document-list.render`
spans measure sorting and template execution respectively. Each records the
document count, and the sort span records the selected sort order. Rendering
can include time spent writing the response.

To trace the frontend within the local `opg-sirius` stack, first start Sirius
normally. From the `opg-sirius` directory, set `LPA_FRONTEND_DIR` to the
absolute path of this frontend worktree, then run:

```sh
export LPA_FRONTEND_DIR=/absolute/path/to/opg-sirius-lpa-frontend
docker compose -f docker-compose.yml -f docker-compose.override.yml \
  -f "$LPA_FRONTEND_DIR/docker/docker-compose.tracing.yml" \
  --profile tracing up -d --build jaeger
docker compose exec -T frontend-proxy nginx -s reload
```

This builds the frontend from the specified worktree and recreates its Sirius
container with tracing enabled. The Jaeger service shares its network namespace
because the frontend's collector address is fixed at `0.0.0.0:4317`. The
tracing override also enables trace export in the Sirius PHP frontend and API.
Recreate those services to pick up the settings:

```sh
docker compose -f docker-compose.yml -f docker-compose.override.yml \
  -f "$LPA_FRONTEND_DIR/docker/docker-compose.tracing.yml" \
  --profile tracing up -d --no-deps frontend-app api-app
docker compose exec -T frontend nginx -s reload
docker compose exec -T api nginx -s reload
```

Only include the tracing override when using this profile. Recreating these
services briefly interrupts requests, and tracing can affect performance. The
Nginx reloads refresh the PHP services' addresses after they are recreated.

Open the document list through Sirius or sort a column, then visit
http://localhost:16686, select the frontend service and find its request trace.
To stop tracing and restore the usual frontend image:

```sh
docker compose -f docker-compose.yml -f docker-compose.override.yml \
  -f "$LPA_FRONTEND_DIR/docker/docker-compose.tracing.yml" \
  --profile tracing stop jaeger
docker compose -f docker-compose.yml -f docker-compose.override.yml \
  up -d --no-deps --force-recreate lpa-frontend frontend-app api-app
docker compose exec -T frontend-proxy nginx -s reload
docker compose exec -T frontend nginx -s reload
docker compose exec -T api nginx -s reload
```

Use the browser's Network and Performance panels when opening the list or
sorting a column to compare request time with client-side processing and
painting. The spans measure server work, not browser rendering. Avoid sharing
request URLs, database spans or other trace details that may contain personal
information. Jaeger stores these local traces in memory.

## Development

For CI Like linting locally you can run

```
make go-lint
make npm-lint
# or to run both linters simply
make lint
```

To run the entire CI build locally just run

```
make
```
