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
