package scorer

import (
	"math"
	"sync"
	"time"

	"cdn-quality-monitor/internal/probe"
)

// Weights for different quality dimensions
const (
	WeightHTTPLatency   = 0.25
	WeightTCPLatency    = 0.15
	WeightDNSLatency    = 0.10
	WeightBandwidth     = 0.30
	WeightAvailability  = 0.20
)

// Thresholds for scoring
const (
	ExcellentLatencyMs = 50.0
	GoodLatencyMs      = 150.0
	PoorLatencyMs      = 500.0

	ExcellentBandwidthMbps = 100.0
	GoodBandwidthMbps      = 50.0
	PoorBandwidthMbps      = 10.0
)

// NodeScore represents the quality score of a CDN node
type NodeScore struct {
	NodeName          string
	Provider          string
	Region            string
	OverallScore      float64
	HTTPLatencyScore  float64
	TCPLatencyScore   float64
	DNSLatencyScore   float64
	BandwidthScore    float64
	AvailabilityScore float64
	LastUpdated       time.Time
}

// Scorer calculates quality scores for CDN nodes
type Scorer struct {
	mu     sync.RWMutex
	scores map[string]*NodeScore
}

// NewScorer creates a new Scorer
func NewScorer() *Scorer {
	return &Scorer{
		scores: make(map[string]*NodeScore),
	}
}

// CalculateScore calculates the quality score from a probe result
func (s *Scorer) CalculateScore(result probe.Result) *NodeScore {
	score := &NodeScore{
		NodeName:    result.Node.Name,
		Provider:    extractProvider(result.Node.Name),
		Region:      result.Node.Region,
		LastUpdated: result.Timestamp,
	}

	// Calculate individual dimension scores
	score.HTTPLatencyScore = scoreLatency(result.HTTPLatency.Milliseconds())
	score.TCPLatencyScore = scoreLatency(result.TCPLatency.Milliseconds())
	score.DNSLatencyScore = scoreLatency(result.DNSLatency.Milliseconds())
	score.BandwidthScore = scoreBandwidth(result.DownloadBandwidth)
	score.AvailabilityScore = scoreAvailability(result.HTTPAvailable, result.TCPAvailable, result.DNSAvailable)

	// Calculate weighted overall score
	score.OverallScore = (score.HTTPLatencyScore * WeightHTTPLatency) +
		(score.TCPLatencyScore * WeightTCPLatency) +
		(score.DNSLatencyScore * WeightDNSLatency) +
		(score.BandwidthScore * WeightBandwidth) +
		(score.AvailabilityScore * WeightAvailability)

	// Store the score
	s.mu.Lock()
	s.scores[result.Node.Name] = score
	s.mu.Unlock()

	return score
}

// GetScore retrieves the score for a specific node
func (s *Scorer) GetScore(nodeName string) *NodeScore {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.scores[nodeName]
}

// GetAllScores retrieves all node scores
func (s *Scorer) GetAllScores() []*NodeScore {
	s.mu.RLock()
	defer s.mu.RUnlock()

	scores := make([]*NodeScore, 0, len(s.scores))
	for _, score := range s.scores {
		scores = append(scores, score)
	}
	return scores
}

// GetTopNodes returns the top N nodes by score
func (s *Scorer) GetTopNodes(n int) []*NodeScore {
	allScores := s.GetAllScores()

	// Sort by overall score (descending)
	for i := 0; i < len(allScores); i++ {
		for j := i + 1; j < len(allScores); j++ {
			if allScores[j].OverallScore > allScores[i].OverallScore {
				allScores[i], allScores[j] = allScores[j], allScores[i]
			}
		}
	}

	if n > len(allScores) {
		n = len(allScores)
	}
	return allScores[:n]
}

// GetTopNodesByRegion returns the top node for a specific region
func (s *Scorer) GetTopNodesByRegion(region string) *NodeScore {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var topScore *NodeScore
	for _, score := range s.scores {
		if score.Region == region || score.Region == "global" {
			if topScore == nil || score.OverallScore > topScore.OverallScore {
				topScore = score
			}
		}
	}
	return topScore
}

// scoreLatency converts latency (ms) to a 0-100 score
func scoreLatency(latencyMs int64) float64 {
	if latencyMs <= 0 {
		return 0
	}

	latency := float64(latencyMs)

	switch {
	case latency <= ExcellentLatencyMs:
		return 100.0
	case latency <= GoodLatencyMs:
		// Linear interpolation between 100 and 70
		return 100 - (latency-ExcellentLatencyMs)/(GoodLatencyMs-ExcellentLatencyMs)*30
	case latency <= PoorLatencyMs:
		// Linear interpolation between 70 and 30
		return 70 - (latency-GoodLatencyMs)/(PoorLatencyMs-GoodLatencyMs)*40
	default:
		// Exponential decay for very poor latency
		return math.Max(0, 30*math.Exp(-(latency-PoorLatencyMs)/500))
	}
}

// scoreBandwidth converts bandwidth (Mbps) to a 0-100 score
func scoreBandwidth(bandwidthMbps float64) float64 {
	if bandwidthMbps <= 0 {
		return 0
	}

	switch {
	case bandwidthMbps >= ExcellentBandwidthMbps:
		return 100.0
	case bandwidthMbps >= GoodBandwidthMbps:
		// Linear interpolation between 70 and 100
		return 70 + (bandwidthMbps-GoodBandwidthMbps)/(ExcellentBandwidthMbps-GoodBandwidthMbps)*30
	case bandwidthMbps >= PoorBandwidthMbps:
		// Linear interpolation between 30 and 70
		return 30 + (bandwidthMbps-PoorBandwidthMbps)/(GoodBandwidthMbps-PoorBandwidthMbps)*40
	default:
		// Linear interpolation between 0 and 30
		return (bandwidthMbps / PoorBandwidthMbps) * 30
	}
}

// scoreAvailability calculates availability score
func scoreAvailability(httpAvail, tcpAvail, dnsAvail bool) float64 {
	score := 0.0

	if httpAvail {
		score += 50.0
	}
	if tcpAvail {
		score += 30.0
	}
	if dnsAvail {
		score += 20.0
	}

	return score
}

// extractProvider extracts provider name from node name
func extractProvider(nodeName string) string {
	// Simple extraction: take prefix before first dash
	for i, c := range nodeName {
		if c == '-' {
			return nodeName[:i]
		}
	}
	return nodeName
}
