# Build and publish the Docker image

This fork's image is published on Docker Hub as [`yaminmahdi/mailpit`](https://hub.docker.com/r/yaminmahdi/mailpit). Build it from a clean checkout and publish it with the Docker CLI. The upstream GitHub workflows push to `axllent/mailpit` and need its secrets, so they don't apply here.

## Tags

Each image gets two tags:

- `latest`, which moves with every publish. Deployments follow this tag.
- `v<upstream version>-sms-<short commit>`, for example `v1.35.1-sms-75928f6`. This tag never moves. Use it to roll back or to hold a version.

The upstream version is the latest upstream tag in the history (`git describe --tags --abbrev=0`). The commit is the fork commit the image is built from.

## Build

Commit first, so the tag names exactly what is in the image. Uncommitted changes would be built in but wouldn't appear in the tag.

```sh
git status --short        # must print nothing
SHA=$(git rev-parse HEAD)
TAG=$(git describe --tags --abbrev=0)-sms-$(git rev-parse --short=7 HEAD)
IMG=yaminmahdi/mailpit

docker build --provenance=false --build-arg VERSION=$TAG \
  --label org.opencontainers.image.source=https://github.com/YaminMahdi/mailpit \
  --label org.opencontainers.image.url=https://github.com/YaminMahdi/mailpit \
  --label org.opencontainers.image.documentation=https://github.com/YaminMahdi/mailpit/blob/main/docs/sms.md \
  --label org.opencontainers.image.description="Mailpit with SMS capture (SMSpit-style POST /api/messages)" \
  --label org.opencontainers.image.revision=$SHA \
  -t $IMG:$TAG -t $IMG:latest .
```

The build runs `npm ci` and the Go compile inside the Dockerfile, so it needs neither Node nor Go on the host. It takes 1–2 minutes. `.dockerignore` keeps `node_modules` and the end-to-end tests out of the context.

To build a pushed commit without a checkout, use the Git URL as the context: `docker build … "https://github.com/YaminMahdi/mailpit.git#$SHA"`.

If the build stops at `apk upgrade` with `DNS: transient error` and exit code 99, the build container can't resolve names. This happens on a VPN. Add `--network host` to the `docker build` command.

This builds for the host's architecture only, usually `linux/amd64`. For more architectures, see [Multiple architectures](#multiple-architectures).

## Check it

```sh
docker run --rm $IMG:$TAG version        # prints the tag
docker run --rm -d --name mailpit-check -p 127.0.0.1:18025:8025 -e MP_ENABLE_SMS=true $IMG:$TAG
curl -s http://127.0.0.1:18025/api/messages -H 'Content-Type: application/json' \
  -d '{"to":"+8801700000000","from":"check","message":"Your OTP is 004821"}'
curl -s 'http://127.0.0.1:18025/api/v1/search?query=channel:sms' | grep -o '"OTP":"[0-9]*"'   # "OTP":"004821"
docker rm -f mailpit-check
```

If `curl` gets no answer from the published ports, for example on a VPN, run the same checks inside the container: `docker exec mailpit-check wget -qO- http://localhost:8025/api/v1/messages`.

## Publish

```sh
docker login                       # once per machine, as yaminmahdi
docker push $IMG:$TAG
docker push $IMG:latest
```

A new Docker Hub repository is public by default. Pull it anonymously to confirm: `docker logout && docker pull $IMG:$TAG`.

If a push times out on `registry-1.docker.io`, check the VPN or network and run it again. Layers that were already uploaded are skipped.

## Multiple architectures

To publish `amd64` and `arm64` under the same tags, build and push in one step with Buildx. This needs QEMU emulation for the other architecture, and the Node and Go build under emulation takes several times longer.

```sh
docker buildx create --use --name mailpit-multi   # once
docker buildx build --platform linux/amd64,linux/arm64 --provenance=false --push \
  --build-arg VERSION=$TAG --label org.opencontainers.image.revision=$SHA \
  -t $IMG:$TAG -t $IMG:latest .
```

## Deploy a new image

Run the service on `latest` and let Compose pull on every start:

```yaml
  mailpit:
    image: yaminmahdi/mailpit:latest
    pull_policy: always
```

Without `pull_policy: always`, Compose only pulls an image it doesn't have yet and keeps the first `latest` it downloaded. Publishing doesn't change a running container. After a publish, recreate it on the server:

```sh
docker compose up -d mailpit
```

To roll back, replace `latest` with the last good versioned tag and run the same command. Switch back to `latest` once a fixed image is published. The versioned tags on [Docker Hub](https://hub.docker.com/r/yaminmahdi/mailpit/tags) list every published image.

The database volume is kept. Messages stored by an older image keep their old copy and code buttons. To recompute them, stop Mailpit, back up the database, run `mailpit reindex` against it, then start Mailpit again:

```sh
docker compose stop mailpit
docker compose run --rm --no-deps --entrypoint /mailpit mailpit reindex /data/mailpit.db
docker compose start mailpit
```
