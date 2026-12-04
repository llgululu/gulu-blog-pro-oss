package aiprovider

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type privateHTTPContextKey struct{}

func hostAllowed(h string, allow []string) bool {
	for _, v := range allow {
		if strings.EqualFold(strings.TrimSpace(v), h) {
			return true
		}
	}
	return false
}
func validIP(ip net.IP, allowed bool) bool {
	if ip == nil || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return false
	}
	// Metadata endpoints and shared-address space never become model gateways.
	if v4 := ip.To4(); v4 != nil && (v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 || ip.Equal(net.ParseIP("168.63.129.16"))) {
		return false
	}
	if ip.Equal(net.ParseIP("fd00:ec2::254")) || (!ip.IsGlobalUnicast() && !ip.IsLoopback()) {
		return false
	}
	if allowed {
		return true
	}
	return !ip.IsLoopback() && !ip.IsPrivate() && ip.IsGlobalUnicast()
}
func ValidateURL(raw string, allow []string) error {
	u, e := url.Parse(raw)
	if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("API 地址无效")
	}
	h := u.Hostname()
	if u.Scheme == "http" && !hostAllowed(h, allow) {
		return errors.New("外部模型服务必须使用 HTTPS；内网 HTTP 服务须通过 AI_ALLOWED_PRIVATE_HOSTS 显式放行")
	}
	if ip := net.ParseIP(h); ip != nil && !validIP(ip, hostAllowed(h, allow)) {
		return errors.New("API 地址不允许访问该网络")
	}
	if strings.EqualFold(h, "localhost") && !hostAllowed(h, allow) {
		return errors.New("API 地址不允许访问本机")
	}
	return nil
}
func safeTransport(allow []string) *http.Transport {
	return &http.Transport{Proxy: nil, TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 30 * time.Second, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		h, p, e := net.SplitHostPort(addr)
		if e != nil {
			return nil, errors.New("API 地址无效")
		}
		ips, e := net.DefaultResolver.LookupIPAddr(ctx, h)
		if e != nil {
			return nil, errors.New("模型服务域名解析失败")
		}
		for _, ip := range ips {
			if privateOnly, _ := ctx.Value(privateHTTPContextKey{}).(bool); privateOnly && !ip.IP.IsPrivate() && !ip.IP.IsLoopback() {
				return nil, errors.New("HTTP 模型服务只允许访问显式放行的内网或回环地址")
			}
			if !validIP(ip.IP, hostAllowed(h, allow)) {
				return nil, errors.New("模型服务解析到禁止访问的网络")
			}
		}
		d := net.Dialer{Timeout: 10 * time.Second}
		for _, ip := range ips {
			conn, err := d.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), p))
			if err == nil {
				return conn, nil
			}
		}
		return nil, errors.New("无法连接模型服务")
	}}
}
