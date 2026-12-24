# tsnet serverless host

A Go HTTP app that runs mounted Node.js functions on your tailnet. Go handles device-tag authorization and starts a private Hono worker. Docker hosts Go app which serves Node.js apps.

Enabling rapid development of node.js apps to be hosted anywhere within a tailnet; allows distrobution of serverless runtimes/apps to be localized and resilient.

## Build

```sh
docker build -t tsnet-app .
```

## Run

Put `TS_AUTHKEY=your-tailscale-auth-key` in `./.env`. Set `APP_ACCESS` in the same file as raw JSON.

```dotenv
APP_ACCESS={"hello":["tag:demo-client"],"echo":["tag:demo-writer"],"slug":["tag:demo-client","tag:demo-writer"]}
```

A caller needs one listed tag on its Tailscale device, plus access to port `8080` under your tailnet policy. An app with an empty or missing allowlist returns `403`. Run the container from the repo root.

```sh
docker run --name tsnet-app \
  --env-file ./.env \
  --mount "type=bind,src=$PWD/apps,dst=/app/apps,readonly" \
  -v tsnet-state:/var/lib/tsnet \
  tsnet-app
```

Omit the bind mount to use the demos bundled in the image. For interactive enrollment, leave `TS_AUTHKEY` unset in `./.env` and open the authentication URL from the first-start logs. Node loads the apps while Tailscale connects. Set `TS_HOSTNAME` to change the device name. The named volume preserves enrollment across restarts.

From a device with the required tag, call the apps over the tailnet.

```sh
curl 'http://tsnet-app:8080/apps/hello?name=Ada'
curl 'http://tsnet-app:8080/apps/echo' -H 'Content-Type: application/json' -d '{"ok":true}'
curl 'http://tsnet-app:8080/apps/slug?text=Hello%20World'
```

`http://tsnet-app:8080/` serves the Go greeting to devices that can reach it. The Node worker uses a private Unix socket, so Docker needs no published ports or `/dev/net/tun`.

## Add an app

Create `apps/<name>/index.mjs` with a default export that takes a Web `Request` and returns a Web `Response`. Use lowercase letters, digits, and hyphens in the folder name and start it with a letter or digit.

```js
export default async function (request) {
  return Response.json({ method: request.method });
}
```

For dependencies, put `package.json` and `package-lock.json` in the same folder. At boot, the worker copies the mounted source and installs production dependencies in a writable temporary directory. Add the app to `APP_ACCESS` and recreate the container to serve it at `/apps/<name>`. Mount apps you trust, since they share one Node process. If an app fails to load, its name appears in the logs and the container exits.
