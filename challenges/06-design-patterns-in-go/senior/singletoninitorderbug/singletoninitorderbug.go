// Package singletoninitorderbug — Gopher Workplace challenge.
package singletoninitorderbug

import "strings"

// Settings is the process-wide settings singleton.
type Settings struct {
	Region   string
	Replicas int
}

// settings is populated by loadSettings during package initialisation.
var settings *Settings

func loadSettings() {
	settings = &Settings{Region: "eu-west", Replicas: 3}
}

// Endpoint is the address derived from the settings.
//
// CHANGE CODE BELOW THIS LINE
var Endpoint = buildEndpoint()

func init() {
	loadSettings()
}

// buildEndpoint renders the endpoint for the loaded settings.
func buildEndpoint() string {
	if settings == nil {
		return "db.unknown.svc"
	}
	return "db." + settings.Region + ".svc"
}

// CHANGE CODE ABOVE THIS LINE

// Region reports the configured region.
func Region() string {
	if settings == nil {
		return ""
	}
	return settings.Region
}

// Replicas reports the configured replica count.
func Replicas() int {
	if settings == nil {
		return 0
	}
	return settings.Replicas
}

// ShardNames returns one shard name per replica, derived from the endpoint.
//
// Examples:
//
//	ShardNames() => ["db.eu-west.svc-0" "db.eu-west.svc-1" "db.eu-west.svc-2"]
func ShardNames() []string {
	out := make([]string, 0, Replicas())
	for i := range Replicas() {
		out = append(out, Endpoint+"-"+string(rune('0'+i)))
	}
	return out
}

// EndpointHost is the endpoint without its "db." prefix.
func EndpointHost() string { return strings.TrimPrefix(Endpoint, "db.") }
