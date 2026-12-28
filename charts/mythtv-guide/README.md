# mythtv-guide

Web UI for the MythTV program guide and its recordings.

```sh
helm install mythtv-guide oci://ghcr.io/marquiz/charts/mythtv-guide \
  --version <X.Y.Z> --set backendURL=http://mythtv:6544
```

Version `X.Y.Z` of the chart installs image `vX.Y.Z`. Version `0.0.0-main` is
the latest build of `main` and is overwritten on every push: set
`image.pullPolicy=Always` with it, and restart the pod to update, as
`helm upgrade` alone does not.

The chart creates a Deployment and a ClusterIP Service on port 80, and leaves
exposing the Service to you. The pod runs as non-root with no capabilities, a
read-only root filesystem and no service account token.

## Network policy

`networkPolicy` limits what the pod can connect to, and who can connect to it:

```yaml
networkPolicy:
  enabled: true
  from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: ingress-nginx
  egress:
    # MythTV
    - to: [{ipBlock: {cidr: 192.0.2.10/32}}]
      ports: [{port: 6544}]
    # The login's provider
    - to: [{ipBlock: {cidr: 192.0.2.20/32}}]
      ports: [{port: 443}]
```

A network policy cannot have hostnames, so give the addresses that `backendURL`
and `oidc.issuerURL` lead to. For something in the same cluster, use a
`podSelector` or `namespaceSelector` and the port of the pod, not the address
and port of its Service.

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| allowedHosts | list | `[]` | Hostnames that the guide is used with, e.g. `[guide.example]`. Others are refused, apart from IP addresses, names without a dot, and the hostname in `oidc.redirectURL` |
| backendAuth.existingSecret | string | `""` | Name of a Secret with the keys `username` and `password`: the MythTV account that the server logs in with. Needed if MythTV requires a login |
| backendURL | string | `""` | URL of the MythTV backend, e.g. `http://mythtv:6544`. Required |
| customExpressions | bool | `false` | With `writesEnabled`, also allow recording rules with one's own SQL expression. MythTV runs it in its database, so allow it only if you trust everyone who can use the guide |
| image.digest | string | `""` | Image digest, e.g. `sha256:...`. If set, it decides the image, not the tag |
| image.pullPolicy | string | `"IfNotPresent"` | Image pull policy. Use `Always` with the rolling `v0.0.0-main` tag |
| image.repository | string | `"ghcr.io/marquiz/mythtv-guide"` | Image repository |
| image.tag | string | the chart's `appVersion` | Image tag |
| logLevel | string | `"info"` | Log level: `debug`, `info`, `warn` or `error`. `debug` adds the calls to MythTV and the health checks |
| nativeUIURL | string | `""` | Public URL of MythTV's own web app |
| networkPolicy.egress | list | `[]` | NetworkPolicy egress rules for MythTV and, with `oidc`, the provider. Required if enabled. DNS is always allowed. See the example in the README |
| networkPolicy.enabled | bool | `false` | Limit the pod's connections with a NetworkPolicy. The cluster's network plugin must support it |
| networkPolicy.from | list | `[]` | Who can connect to the guide, as NetworkPolicy peers, e.g. the ingress controller's namespace. Empty is everyone |
| oidc.clientID | string | `""` | Client ID |
| oidc.existingSecret | string | `""` | Name of a Secret with the client secret in the key `client_secret` |
| oidc.issuerURL | string | `""` | Issuer URL, exactly as in the provider's discovery document |
| oidc.redirectURL | string | `""` | Public URL of the guide with the path `/auth/callback`, e.g. `https://guide.example/auth/callback` |
| recordingOptions.main | list | `["group"]` | Options that are always visible |
| recordingOptions.more | list | the others, except `startEarly`, `endLate` and `priority` | Options under "More options" |
| requireLogin | bool | `false` | Refuse to start if `oidc` is not set. Use it when the guide is reachable from the internet |
| resources | object | `{"limits":{"memory":"256Mi"},"requests":{"cpu":"10m","memory":"32Mi"}}` | Container resources |
| timezone | string | `"UTC"` | Time zone for local days, e.g. `Europe/Helsinki` |
| writesEnabled | bool | `false` | Allow scheduling and removing recordings, for everyone who can use the guide. Without `oidc` that is anyone who can reach the service |
