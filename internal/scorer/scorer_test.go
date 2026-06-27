package scorer

import (
	"testing"
	"time"

	"cdn-quality-monitor/internal/config"
	"cdn-quality-monitor/internal/probe"
)

func TestScoreLatency(t *testing.T) {
	tests := []struct {
		latencyMs int64
		minScore  float64
		maxScore  float64
	}{
		{30, 90, 100},   // Excellent
		{100, 70, 100},  // Good
		{300, 30, 70},   // Poor
		{1000, 0, 30},   // Very poor
	}

	for _, tt := range tests {
		score := scoreLatency(tt.latencyMs)
		if score < tt.minScore || score > tt.maxScore {
			t.Errorf("scoreLatency(%d) = %.2f, want between %.2f and %.2f",
				tt.latencyMs, score, tt.minScore, tt.maxScore)
		}
	}
}

func TestScoreBandwidth(t *testing.T) {
	tests := []struct {
		bandwidth float64
		minScore  float64
		maxScore  float64
	}{
		{150, 95, 100},  // Excellent
		{75, 70, 100},   // Good
		{25, 30, 70},    // Poor
		{5, 0, 30},      // Very poor
	}

	for _, tt := range tests {
		score := scoreBandwidth(tt.bandwidth)
		if score < tt.minScore || score > tt.maxScore {
			t.Errorf("scoreBandwidth(%.2f) = %.2f, want between %.2f and %.2f",
				tt.bandwidth, score, tt.minScore, tt.maxScore)
		}
	}
}

func TestScoreAvailability(t *testing.T) {
	tests := []struct {
		http     bool
		tcp      bool
		dns      bool
		expected float64
	}{
		{true, true, true, 100.0},
		{true, true, false, 80.0},
		{true, false, false, 50.0},
		{false, false, false, 0.0},
	}

	for _, tt := range tests {
		score := scoreAvailability(tt.http, tt.tcp, tt.dns)
		if score != tt.expected {
			t.Errorf("scoreAvailability(%v, %v, %v) = %.2f, want %.2f",
				tt.http, tt.tcp, tt.dns, score, tt.expected)
		}
	}
}

func TestCalculateScore(t *testing.T) {
	scorer := NewScorer()

	result := probe.Result{
		Node: config.CDNNode{
			Name:   "test-node-1",
			Region: "us-east",
		},
		Timestamp:         time.Now(),
		HTTPLatency:       50 * time.Millisecond,
		TCPLatency:        30 * time.Millisecond,
		DNSLatency:        20 * time.Millisecond,
		DownloadBandwidth: 100.0,
		HTTPAvailable:     true,
		TCPAvailable:      true,
		DNSAvailable:      true,
	}

	score := scorer.CalculateScore(result)

	if score.OverallScore < 90.0 || score.OverallScore > 100.0 {
		t.Errorf("CalculateScore with excellent metrics = %.2f, want > 90", score.OverallScore)
	}

	if score.NodeName != "test-node-1" {
		t.Errorf("NodeName = %s, want test-node-1", score.NodeName)
	}
}

func TestGetTopNodes(t *testing.T) {
	scorer := NewScorer()

	// Add multiple node scores
	nodes := []probe.Result{
		{
			Node:              config.CDNNode{Name: "node-1", Region: "us"},
			HTTPLatency:       50 * time.Millisecond,
			DownloadBandwidth: 100.0,
			HTTPAvailable:     true,
			TCPAvailable:      true,
			DNSAvailable:      true,
		},
		{
			Node:              config.CDNNode{Name: "node-2", Region: "eu"},
			HTTPLatency:       200 * time.Millisecond,
			DownloadBandwidth: 50.0,
			HTTPAvailable:     true,
			TCPAvailable:      false,
			DNSAvailable:      true,
		},
		{
			Node:              config.CDNNode{Name: "node-3", Region: "apac"},
			HTTPLatency:       100 * time.Millisecond,
			DownloadBandwidth: 75.0,
			HTTPAvailable:     true,
			TCPAvailable:      true,
			DNSAvailable:      true,
		},
	}

	for _, node := range nodes {
		scorer.CalculateScore(node)
	}

	topNodes := scorer.GetTopNodes(2)

	if len(topNodes) != 2 {
		t.Errorf("GetTopNodes(2) returned %d nodes, want 2", len(topNodes))
	}

	// Verify they're sorted by score
	if topNodes[0].OverallScore < topNodes[1].OverallScore {
		t.Error("GetTopNodes not sorted by score descending")
	}
}
