# PicoShare (hardened)

[![License](http://img.shields.io/:license-agpl-blue.svg?style=flat-square)](LICENSE)

## Overview

This is a security-focused hard fork of [PicoShare](https://github.com/mtlynch/picoshare) by Michael Lynch, licensed under AGPL-3.0. PicoShare is a minimalist, self-hosted web app that makes it easy to share files on the web without restrictions on size, file type, or media format.

This fork ships as a hardened container image built on [Project Hummingbird](https://hummingbird-project.io/) base images, and it targets rootless [Podman Quadlets](https://docs.podman.io/en/latest/markdown/podman-quadlet.1.html). It drops tooling and deployment paths that it doesn't need, including the Litestream data replication that upstream bundled. Security fixes come from upstream by cherry-pick only.

[![PicoShare demo](docs/readme-assets/demo.gif)](docs/readme-assets/demo-full.gif)

## Why PicoShare?

There are a million services for sharing files, but none of them are quite like PicoShare. Here are PicoShare's advantages:

- **Direct download links**: PicoShare gives you a direct download link you can share with anyone. They can view or download the file with no ads or signups.
- **No file restrictions**: Unlike sites like imgur, Vimeo, or SoundCloud that only allow you to share specific types of files, PicoShare lets you share any file of any size.
- **No resizing/re-encoding**: If you upload media like images, video, or audio, PicoShare never forces you to wait on re-encoding. You get a direct download link as soon as you upload the file, and PicoShare never resizes or re-encodes your file.

## Run with Podman

Create the shared secret first. This passphrase is the admin login:

```bash
printf '%s' 'a-long-passphrase' | podman secret create picoshare-secret -
```

Then run the image:

```bash
podman run --rm -p 4001:4001 -v picoshare-data:/data \
  --secret picoshare-secret,target=/run/secrets/picoshare-secret \
  -e PS_SHARED_SECRET_FILE=/run/secrets/picoshare-secret \
  ghcr.io/abyrne55/picoshare-hardened:main
```

Port 4001 is unprivileged, so rootless Podman needs no special sysctl to publish it. The image is published for x86-64 and arm64 with the tags `:main` and `:latest`.

## Deploy with a rootless Podman Quadlet

Each step below runs as your normal user, not as root.

1. Store the passphrase as a Podman secret:

   ```bash
   printf '%s' 'a-long-passphrase' | podman secret create picoshare-secret -
   ```

2. Create the units directory:

   ```bash
   mkdir -p ~/.config/containers/systemd
   ```

3. Define the data volume as a [volume unit](https://docs.podman.io/en/latest/markdown/podman-volume.unit.5.html). Save this as `~/.config/containers/systemd/picoshare-data.volume`:

   ```ini
   [Volume]
   VolumeName=picoshare-data
   ```

4. Save the container unit as `~/.config/containers/systemd/picoshare.container`:

   ```ini
   [Unit]
   Description=PicoShare

   [Container]
   Image=ghcr.io/abyrne55/picoshare-hardened:main
   PublishPort=4001:4001
   Volume=picoshare-data.volume:/data
   Secret=picoshare-secret,type=mount,target=/run/secrets/picoshare-secret
   Environment=PS_SHARED_SECRET_FILE=/run/secrets/picoshare-secret
   HealthCmd=/usr/local/bin/healthcheck
   HealthInterval=30s
   HealthStartPeriod=30s
   HealthOnFailure=kill
   ReadOnly=true
   NoNewPrivileges=true
   DropCapability=ALL

   [Service]
   Restart=always

   [Install]
   WantedBy=default.target
   ```

   `HealthOnFailure=kill` makes Podman kill the container when the health check fails, and `Restart=always` in `[Service]` makes systemd start it again.

   Because `Volume=` names the `.volume` unit, systemd creates the volume before it starts the container.

5. Load and start the units:

   ```bash
   systemctl --user daemon-reload
   systemctl --user start picoshare.service
   ```

6. Optional: so that the service starts at boot without a login session, run `loginctl enable-linger $USER`.

## TLS and reverse proxy

PicoShare serves plain HTTP only. Terminate TLS in a reverse proxy.

- Set `PS_BEHIND_PROXY=true` only behind a proxy that overwrites the `X-Forwarded-*` headers.
- The proxy must forward `X-Forwarded-Proto` for the HTTP-to-HTTPS upgrade to work.
- Don't set the variable when you expose the port directly.

## Backups

This fork removed Litestream, so backups are your job.

- Stop the container, then export the volume with `podman volume export picoshare-data > backup.tar`, or snapshot the filesystem.
- For an online backup, run `sqlite3 /path/to/store.db ".backup /backup/store.db"` on the host. Find the path with `podman volume inspect picoshare-data`.
- Never copy only `store.db` while PicoShare runs, because recent writes live in the write-ahead log.

## The container image

The `Containerfile` has three stages: a Go build, a Rust build of `healthcheck` (a small dependency-free program), and a runtime stage on `quay.io/hummingbird/static`. The image has no shell and no libc. `/usr/local/bin/healthcheck` requests `http://127.0.0.1:$PORT/healthz` and exits 0 only on a healthy answer. Use it as `HealthCmd`, as in the Quadlet above.

The server:

- Runs as the unprivileged user 65532.
- Can write only under `/data`. A bind mount must belong to user 65532 (`podman unshare chown 65532 <dir>`).
- Stores its database at `/data/store.db` by default.

The image works with a read-only root filesystem and needs no `/tmp` mount, because the server writes only under `/data`. The read-only Podman secret mount (mode 0444) is readable by user 65532, so no `uid` or `mode` options are needed.

`scripts/container-check.sh` boots the image and checks that it serves requests, stops on SIGTERM with exit code 0, and restarts on the same volume with a read-only root:

```bash
podman build -t picoshare .
CONTAINER_IMAGE=localhost/picoshare scripts/container-check.sh
```

## Develop and test

`./dev` runs one command in the dev image with the repo mounted. Build the image once:

```bash
podman build -t picoshare-dev -f Containerfile.dev .
```

Then:

```bash
./dev go test ./...
./dev gofmt -s -l .     # must print nothing
./dev go vet ./...
./dev                   # a shell in the image
```

### CI

The workflows are in `.github/workflows`. A pull request against `main` checks formatting, vet, and tests in the dev image, and builds the runtime image and runs `scripts/container-check.sh` on it. A push to `main` builds both architectures on native runners and publishes `ghcr.io/abyrne55/picoshare-hardened`.

## Configuration

| Name                    | Meaning                                                                                                                      |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `PORT`                  | TCP port on which to listen for HTTP connections (default 4001).                                                             |
| `PS_BEHIND_PROXY`       | Boolean (`true`, `false`, `1`, `0`). Enable only behind a trusted reverse proxy. PicoShare refuses to start on other values. |
| `PS_SHARED_SECRET_FILE` | Path to a file that holds the admin passphrase. Preferred. Mount it as a Podman secret.                                      |
| `PS_SHARED_SECRET`      | The admin passphrase in the environment. Required if `PS_SHARED_SECRET_FILE` is not set.                                     |
| flag `-db`              | Path to the SQLite database (default `data/store.db`, and `/data/store.db` in the image).                                    |

## PicoShare's scope and future

PicoShare is maintained upstream by Michael Lynch as a hobby project.

Due to time limitations, upstream keeps PicoShare's scope limited to only the features that fit into the maintainer's workflows. This fork keeps that scope and adds only security and hardening changes.

## Third-party clients

These clients are built and maintained by third parties, not by the PicoShare project:

- [picaroa](https://www.picaroa.app) - Native iOS client for PicoShare

## Tips and tricks

### Reclaiming reserved database space

Some users find it surprising that when they delete files from PicoShare, they don't gain back free space on their filesystem.

When you delete files, PicoShare reserves the space for future uploads. To make PicoShare give up the space, follow these steps:

1. Stop the service with `systemctl --user stop picoshare.service`.
1. Run `sqlite3 /path/to/store.db 'VACUUM'`, where the path comes from `podman volume inspect picoshare-data`.
1. Start the service again with `systemctl --user start picoshare.service`.

The database file shrinks as it relinquishes the space that held previously deleted files. The System Information screen then shows the smaller size.

## License

[AGPL-3.0](LICENSE), as upstream. PicoShare is developed by [Michael Lynch](https://github.com/mtlynch/picoshare).
