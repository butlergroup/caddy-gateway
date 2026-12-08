// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: Copyright (c) 2024 Matthew Penner

package caddy

import (
	"net"
	"strconv"

	gateway "github.com/butlergroup/caddy-gateway/internal"
	"github.com/butlergroup/caddy-gateway/internal/layer4"
	"github.com/butlergroup/caddy-gateway/internal/layer4/l4proxy"
	corev1 "k8s.io/api/core/v1"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
	gatewayv1beta1 "sigs.k8s.io/gateway-api/apis/v1beta1"
)

func (i *Input) getUDPServer(s *layer4.Server, l gatewayv1.Listener) (*layer4.Server, error) {
	routes := []*layer4.Route{}
	for _, tr := range i.UDPRoutes {
		if !isRouteForListener(i.Gateway, l, tr.Namespace, tr.Status.RouteStatus) {
			continue
		}

		handlers := []layer4.Handler{}
		for _, rule := range tr.Spec.Rules {
			// We only support a single backend ref as we don't support weights for layer4 proxy.
			if len(rule.BackendRefs) != 1 {
				continue
			}

			bf := rule.BackendRefs[0]
			bor := bf.BackendObjectReference
			if !gateway.IsService(bor) {
				continue
			}

			// Safeguard against nil-pointer dereference.
			if bor.Port == nil {
				continue
			}

			// Get the service.
			//
			// TODO: is there a more efficient way to do this?
			// We currently list all services and forward them to the input,
			// then iterate over them.
			//
			// Should we just use the Kubernetes client instead?
			backendNamespace := gateway.NamespaceDerefOr(bor.Namespace, tr.Namespace)
			backendName := bor.Name
			// Cross-namespace backends need a ReferenceGrant in the target
			// namespace; without this check the grant was reported as missing in
			// the route status while the upstream was still programmed.
			if backendNamespace != tr.Namespace && !i.grantAllows(
				gatewayv1beta1.ReferenceGrantFrom{
					Group:     gatewayv1.Group(gatewayv1.GroupName),
					Kind:      gatewayv1.Kind("UDPRoute"),
					Namespace: gatewayv1.Namespace(tr.Namespace),
				},
				gatewayv1beta1.ReferenceGrantTo{
					Group: gatewayv1.Group(""),
					Kind:  gatewayv1.Kind("Service"),
					Name:  &backendName,
				},
				backendNamespace,
			) {
				continue
			}
			var service corev1.Service
			for _, s := range i.Services {
				if s.Namespace != backendNamespace {
					continue
				}
				if s.Name != string(bor.Name) {
					continue
				}
				service = s
				break
			}
			if service.Name == "" {
				// Invalid service reference.
				continue
			}

			handlers = append(handlers, &l4proxy.Handler{
				Upstreams: l4proxy.UpstreamPool{
					&l4proxy.Upstream{
						Dial: []string{"udp/" + net.JoinHostPort(service.Spec.ClusterIP, strconv.Itoa(int(*bor.Port)))},
					},
				},
			})
		}

		// Add the route.
		routes = append(routes, &layer4.Route{
			Handlers: handlers,
		})
	}

	// Update the routes on the server.
	s.Routes = append(s.Routes, routes...)
	return s, nil
}
