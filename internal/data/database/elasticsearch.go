package database

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/lengyue1084/gin-kit/internal/conf"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

type compatTransport struct {
	wrapped http.RoundTripper
}

func (t *compatTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.wrapped.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	resp.Header.Set("X-Elastic-Product", "Elasticsearch")
	return resp, nil
}

func NewElasticsearchClient(config *conf.Conf, log *logger.Logger) (*elasticsearch.Client, func(), error) {
	addresses := config.Conf.GetStringSlice("data.elasticsearch.addresses")
	maxIdleConns := config.Conf.GetInt("data.elasticsearch.max_idle_conns_per_host")
	if maxIdleConns <= 0 {
		maxIdleConns = 10
	}
	dialTimeout := config.Conf.GetDuration("data.elasticsearch.dial_timeout")
	if dialTimeout <= 0 {
		dialTimeout = 5 * time.Second
	}
	headerTimeout := config.Conf.GetDuration("data.elasticsearch.response_header_timeout")
	if headerTimeout <= 0 {
		headerTimeout = 10 * time.Second
	}

	baseTransport := &http.Transport{
		MaxIdleConnsPerHost:   maxIdleConns,
		ResponseHeaderTimeout: headerTimeout,
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: config.Conf.GetBool("data.elasticsearch.skip_tls_verify")},
		DialContext:           (&net.Dialer{Timeout: dialTimeout}).DialContext,
	}
	cfg := elasticsearch.Config{
		Addresses: addresses,
		Username:  config.Conf.GetString("data.elasticsearch.username"),
		Password:  config.Conf.GetString("data.elasticsearch.password"),
		Transport: &compatTransport{wrapped: baseTransport},
	}
	if apiKey := config.Conf.GetString("data.elasticsearch.api_key"); apiKey != "" {
		cfg.APIKey = apiKey
	}
	if fingerprint := config.Conf.GetString("data.elasticsearch.ca_fingerprint"); fingerprint != "" {
		cfg.CertificateFingerprint = fingerprint
	}
	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, nil, err
	}
	res, err := es.Ping()
	if err != nil {
		return nil, nil, err
	}
	defer res.Body.Close()
	if res.IsError() {
		return nil, nil, fmt.Errorf("elasticsearch ping failed: %s", res.Status())
	}
	cleanup := func() {
		log.Info("elasticsearch client released")
	}
	log.Infof("open elasticsearch success, addresses=%v", addresses)
	return es, cleanup, nil
}
