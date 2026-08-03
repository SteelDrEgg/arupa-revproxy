# Arupa RevProxy

A WASM service to create reverse proxy using [Arupa's](https://github.com/SteelDrEgg/Arupa) built-in reverse proxy feature.

## Params format

Each proxy has one JSON upstream value and one or more JSON route values:

```toml
[Services.revproxy.Params]
"proxy.grafana.upstream" = '{"network":"tcp","address":"127.0.0.1:3000","scheme":"http"}'
"proxy.grafana.route1" = '{"pattern":"/grafana/","rewrite":{"prefix":true,"location":true},"access":{"require_auth":true}}'
"proxy.grafana.route2" = '{"method":"POST","pattern":"/grafana/admin/","access":{"require_auth":true,"groups":["operators"]}}'

"proxy.internal.upstream" = '{"network":"unix","address":"/run/internal.sock","scheme":"http"}'
"proxy.internal.route1" = '{"pattern":"/internal/","access":{}}'
```

- `network` is `tcp` or `unix`; Unix addresses must be absolute.
- `scheme` is `http` or `https`.
- An empty route method matches every HTTP method.
- Empty `access` is public, `require_auth` allows any logged-in user, and a
  non-empty `groups` list restricts the route to a group.
- Routes are rewritten to contiguous `route1`, `route2`, … keys whenever they
  are saved in the UI.

## Build

```sh
npm --prefix ui install
make build
make package
```

`make build` produces `dist/revproxy.wasm`; `make package` produces
`plugins/revproxy.plg`.
