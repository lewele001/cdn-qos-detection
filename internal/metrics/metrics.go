package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTPLatency tracks HTTP response latency in milliseconds
	HTTPLatency = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cdn_http_latency_ms",
			Help: "HTTP response latency in milliseconds",
		},
		[]string{"node", "provider", "region"},
	)

	// TCPLatency tracks TCP connection latency in milliseconds
	TCPLatency = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cdn_tcp_latency_ms",
			Help: "TCP connection latency in milliseconds",
		},
		[]string{"node", "provider", "region"},
	)

	// DNSLatency tracks DNS resolution latency in milliseconds
	DNSLatency = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cdn_dns_latency_ms",
			Help: "DNS resolution latency in milliseconds",
		},
		[]string{"node", "provider", "region"},
	)

	// DownloadBandwidth tracks download bandwidth in Mbps
	DownloadBandwidth = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cdn_download_bandwidth_mbps",
			Help: "Download bandwidth in Mbps",
		},
		[]string{"node", "provider", "region"},
	)

	// HTTPAvailability tracks HTTP availability (0 or 1)
	HTTPAvailability = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cdn_http_availability",
			Help: "HTTP availability (0=down, 1=up)",
		},
		[]string{"node", "provider", "region"},
	)

	// TCPAvailability tracks TCP availability (0 or 1)
	TCPAvailability = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cdn_tcp_availability",
			Help: "TCP availability (0=down, 1=up)",
		},
		[]string{"node", "provider", "region"},
	)

	// DNSAvailability tracks DNS availability (0 or 1)
	DNSAvailability = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cdn_dns_availability",
			Help: "DNS availability (0=down, 1=up)",
		},
		[]string{"node", "provider", "region"},
	)

	// QualityScore tracks overall quality score (0-100)
	QualityScore = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cdn_quality_score",
			Help: "Overall quality score (0-100)",
		},
		[]string{"node", "provider", "region"},
	)

	// ProbeTotal tracks total number of probes executed
	ProbeTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cdn_probe_total",
			Help: "Total number of probes executed",
		},
		[]string{"node", "provider", "result"},
	)

	// ProbeErrorsTotal tracks total number of probe errors
	ProbeErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cdn_probe_errors_total",
			Help: "Total number of probe errors",
		},
		[]string{"node", "provider", "error_type"},
	)
)

// RecordProbe records probe metrics
func RecordProbe(node, provider, region string, httpLatencyMs, tcpLatencyMs, dnsLatencyMs, bandwidth float64, httpAvail, tcpAvail, dnsAvail bool) {
	labels := prometheus.Labels{
		"node":     node,
		"provider": provider,
		"region":   region,
	}

	if httpLatencyMs > 0 {
		HTTPLatency.With(labels).Set(httpLatencyMs)
	}
	if tcpLatencyMs > 0 {
		TCPLatency.With(labels).Set(tcpLatencyMs)
	}
	if dnsLatencyMs > 0 {
		DNSLatency.With(labels).Set(dnsLatencyMs)
	}
	if bandwidth > 0 {
		DownloadBandwidth.With(labels).Set(bandwidth)
	}

	if httpAvail {
		HTTPAvailability.With(labels).Set(1)
	} else {
		HTTPAvailability.With(labels).Set(0)
	}

	if tcpAvail {
		TCPAvailability.With(labels).Set(1)
	} else {
		TCPAvailability.With(labels).Set(0)
	}

	if dnsAvail {
		DNSAvailability.With(labels).Set(1)
	} else {
		DNSAvailability.With(labels).Set(0)
	}
}

// RecordQualityScore records the overall quality score
func RecordQualityScore(node, provider, region string, score float64) {
	QualityScore.With(prometheus.Labels{
		"node":     node,
		"provider": provider,
		"region":   region,
	}).Set(score)
}
