# caddy-gateway Helm chart

Installs the caddy-gateway controller: ServiceAccount, RBAC (ClusterRole,
ClusterRoleBinding, Role with the `caddy/config` resource used by
kube-rbac-proxy, leader-election lease), metrics Service, the controller
Deployment and, optionally, a `GatewayClass`.

The chart installs **only the controller**. A Caddy data plane
Deployment/Service (see `example/caddy.yaml`) has to run in every namespace
that hosts Gateways.

## Prerequisites

1. **Gateway API CRDs.** Until the CRD-version fix lands, use a bundle whose
   `ReferenceGrant` still serves `v1beta1`:

   ```sh
   kubectl apply -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.4.1/experimental-install.yaml
   ```

2. **cert-manager + csi-driver.** The controller reads its client certificate
   from `/var/run/secrets/tls` (`ca.crt`, `tls.crt`, `tls.key`) and exits with
   `error reading ca_path: open /var/run/secrets/tls/ca.crt: no such file or
directory` when the volume is missing. The referenced Issuer (default
   `Issuer/caddy`) must exist **in the same namespace as the controller** —
   the CSI volume attributes cannot express an issuer namespace.

   ```sh
   helm install cert-manager jetstack/cert-manager -n cert-manager --create-namespace --set crds.enabled=true
   helm install cert-manager-csi-driver jetstack/cert-manager-csi-driver -n cert-manager
   ```

   Only set `certManager.enabled=false` if you mount the certificate yourself
   through `extraVolumes`/`extraVolumeMounts`.

3. **A LoadBalancer status on the data plane Service.** The controller only
   marks a Gateway `PROGRAMMED` when the Caddy Service has
   `status.loadBalancer.ingress` populated. On a bare metal cluster without a
   load balancer controller, either install one (MetalLB, kube-vip, k3s
   servicelb) or patch the Service status by hand.

## Install

```sh
helm install caddy-gateway ./chart -n caddy-system --create-namespace
```

## Values

| Key                        | Default                     | Description                                                                 |
| -------------------------- | --------------------------- | --------------------------------------------------------------------------- |
| `replicaCount`             | `1`                         | Controller replicas (leader election keeps a single active one).            |
| `image.registry`           | `ghcr.io`                   | Image registry.                                                             |
| `image.repository`         | `butlergroup/caddy-gateway` | Image repository.                                                           |
| `image.tag`                | `latest`                    | Image tag; empty falls back to `.Chart.AppVersion`.                         |
| `namespace.create`         | `true`                      | Create the namespace (with `restricted` Pod Security labels).               |
| `namespace.name`           | `caddy-system`              | Namespace for the controller; defaults to the release namespace when empty. |
| `serviceAccount.create`    | `true`                      | Create the `caddy-gateway` ServiceAccount.                                  |
| `gatewayClass.create`      | `true`                      | Create the `GatewayClass`.                                                  |
| `gatewayClass.name`        | `caddy`                     | GatewayClass name.                                                          |
| `leaderElection.enabled`   | `true`                      | Pass `--leader-elect`.                                                      |
| `leaderElection.leaseName` | `657d83d7.caddyserver.com`  | Lease name granted in the Role.                                             |
| `certManager.enabled`      | `true`                      | Mount the cert-manager CSI volume at `/var/run/secrets/tls`.                |
| `certManager.issuerName`   | `caddy`                     | Issuer used for the client certificate.                                     |
| `certManager.issuerKind`   | `Issuer`                    | `Issuer` or `ClusterIssuer`.                                                |
| `metrics.enabled`          | `true`                      | Create the metrics Service on port 8080.                                    |

Note on image tags: the public GHCR repository carries `latest` and tags up to
`v0.2.12`. The versioned images that match this chart's `appVersion` are
published to the project's private ACR, so overriding `image.tag` to a version
that is not in GHCR will leave the pod in `ImagePullBackOff`.
| `waf.enabled` | `false` | Create a `WAFConfig` and point the `GatewayClass` at it through `spec.parametersRef`. |
| `waf.name` | `default` | Name of the `WAFConfig` object. |
| `waf.engineMode` | `"On"` | ModSecurity engine mode: `On`, `DetectionOnly` or `Off`. |
| `waf.extraDirectives` | `""` | SecLang appended after the CRS, e.g. `SecRuleRemoveById 942100`. |
| `waf.disableCRS` | `false` | Drop the OWASP Core Rule Set and keep only the recommended config. |

## WAF

`waf.enabled=true` renders a `WAFConfig` (CRD `wafconfigs.caddyserver.com`, shipped in
`crds/`) and sets it as the `GatewayClass` parametersRef. The controller then prepends
the `waf` handler to every HTTP rule of the Gateways using that class.

The middleware itself is not part of this chart: it lives in the **data plane binary**.
The Caddy deployment that talks to the controller has to be built with
`github.com/corazawaf/coraza-caddy/v2`, for example:

```dockerfile
FROM caddy:2.11.3-builder AS builder
RUN XCADDY_SETCAP=0 XCADDY_SUDO=0 xcaddy build \
      --with github.com/mholt/caddy-l4@<commit> \
      --with github.com/corazawaf/coraza-caddy/v2@v2.5.0

FROM caddy:2.11.3
COPY --from=builder /usr/bin/caddy /usr/bin/caddy
RUN caddy list-modules | grep -q http.handlers.waf
```

If the image lacks the module, Caddy rejects the generated config and keeps the previous
one, so the Gateway looks programmed while nothing changed.

Rules that proxy to a backend with `appProtocol: kubernetes.io/ws` or
`kubernetes.io/h2c` are never wrapped: Coraza buffers the response, which kills the `101`
of an upgrade and makes gRPC clients time out waiting for the trailer.

A single Gateway can still opt out (or in) with the annotation
`gateway.caddyserver.com/waf: "false"`; the annotation wins over the parametersRef.
