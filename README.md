# tsnet app

A small Go HTTP app that embeds Tailscale with `tsnet`. Docker builds the Go binary, so Go does not need to be installed on the host.

## Build

```sh
docker build -t tsnet-app .
```

## Run

On first start, `tsnet` prints an authentication URL in the container logs. Open it to add the app to your tailnet:

```sh
docker run --name tsnet-app -v tsnet-state:/var/lib/tsnet tsnet-app
docker logs -f tsnet-app
```

Alternatively, provide a Tailscale auth key:

```sh
docker run --name tsnet-app \
  -e TS_AUTHKEY \
  -v tsnet-state:/var/lib/tsnet \
  tsnet-app
```

The app listens on port `8080` over the tailnet. Visit `http://tsnet-app:8080/` from a device on that tailnet. Set `TS_HOSTNAME` to change the device name. The named volume preserves the `tsnet` state across container restarts.

The auth key is read from the `TS_AUTHKEY` environment variable and should be supplied securely. The container uses `tsnet`'s userspace networking, so it does not need host networking or `/dev/net/tun`.

See the [Tailscale tsnet docs](https://tailscale.com/docs/features/tsnet) for more details.
