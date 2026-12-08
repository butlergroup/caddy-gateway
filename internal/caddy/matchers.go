// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: Copyright (c) 2024 Matthew Penner

package caddy

import (
	"fmt"
	"regexp"

	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	"github.com/butlergroup/caddy-gateway/internal/caddyv2/caddyhttp"
)

// getPathMatcher .
// ref; https://caddyserver.com/docs/json/apps/http/servers/routes/match/path/
func (i *Input) getPathMatcher(matcher *caddyhttp.Match, path *gatewayv1.HTTPPathMatch) error {
	if path == nil || path.Value == nil {
		return nil
	}
	value := *path.Value
	if value == "" {
		return nil
	}
	var matchType gatewayv1.PathMatchType
	if path.Type == nil {
		matchType = gatewayv1.PathMatchPathPrefix
	} else {
		matchType = *path.Type
	}

	// If the path is `/` and the match type is a PathPrefix,
	// ignore it. This is just a verbose way of saying "match
	// all paths".
	if value == "/" && matchType == gatewayv1.PathMatchPathPrefix {
		return nil
	}

	switch matchType {
	case gatewayv1.PathMatchExact:
		matcher.Path = caddyhttp.MatchPath{value}
	case gatewayv1.PathMatchPathPrefix:
		matcher.Path = caddyhttp.MatchPath{value + "*"}
	case gatewayv1.PathMatchRegularExpression:
		matcher.PathRE = &caddyhttp.MatchPathRE{
			MatchRegexp: caddyhttp.MatchRegexp{
				Pattern: value,
			},
		}
	}
	return nil
}

// getHeaderMatcher maps HTTPHeaderMatch entries to Caddy's header matchers.
// ref; https://caddyserver.com/docs/json/apps/http/servers/routes/match/header/
//
// Returning early here used to leave the matcher empty, and an empty matcher
// turns the whole rule into a catch-all: the generated route matched every
// request on the hostname instead of only the ones carrying the header.
func (i *Input) getHeaderMatcher(matcher *caddyhttp.Match, v []gatewayv1.HTTPHeaderMatch) error {
	if len(v) == 0 {
		return nil
	}

	for _, m := range v {
		name := string(m.Name)
		matchType := gatewayv1.HeaderMatchExact
		if m.Type != nil {
			matchType = *m.Type
		}

		switch matchType {
		case gatewayv1.HeaderMatchExact:
			if matcher.Header == nil {
				matcher.Header = caddyhttp.MatchHeader{}
			}
			matcher.Header[name] = append(matcher.Header[name], m.Value)
		case gatewayv1.HeaderMatchRegularExpression:
			if _, err := regexp.Compile(m.Value); err != nil {
				return fmt.Errorf("invalid regular expression for header %q: %w", name, err)
			}
			if matcher.HeaderRE == nil {
				matcher.HeaderRE = caddyhttp.MatchHeaderRE{}
			}
			matcher.HeaderRE[name] = &caddyhttp.MatchRegexp{Pattern: m.Value}
		default:
			return fmt.Errorf("unsupported match type %q for header %q", matchType, name)
		}
	}
	return nil
}

// getQueryMatcher maps HTTPQueryParamMatch entries to Caddy's query matcher.
// ref; https://caddyserver.com/docs/json/apps/http/servers/routes/match/query/
//
// Caddy's query matcher only supports exact values, so a regular expression
// here is reported as an error instead of being silently dropped (a dropped
// matcher widens the rule to every request on the hostname).
func (i *Input) getQueryMatcher(matcher *caddyhttp.Match, v []gatewayv1.HTTPQueryParamMatch) error {
	if len(v) == 0 {
		return nil
	}

	if matcher.Query == nil {
		matcher.Query = caddyhttp.MatchQuery{}
	}

	for _, m := range v {
		matchType := gatewayv1.QueryParamMatchExact
		if m.Type != nil {
			matchType = *m.Type
		}
		switch matchType {
		case gatewayv1.QueryParamMatchExact:
			matcher.Query[string(m.Name)] = append(matcher.Query[string(m.Name)], m.Value)
		case gatewayv1.QueryParamMatchRegularExpression:
			return fmt.Errorf("regular expression query parameter match is not supported by the Caddy adapter (parameter %q)", m.Name)
		default:
			return fmt.Errorf("unsupported match type %q for query parameter %q", matchType, m.Name)
		}
	}
	return nil
}

// getMethodMatcher .
// ref; https://caddyserver.com/docs/json/apps/http/servers/routes/match/method/
func (i *Input) getMethodMatcher(matcher *caddyhttp.Match, m *gatewayv1.HTTPMethod) error {
	if m == nil {
		return nil
	}
	matcher.Method = caddyhttp.MatchMethod{string(*m)}
	return nil
}
