package singletoninitorderbug

import (
	"slices"
	"testing"
)

func TestSettingsAreLoaded(t *testing.T) {
	if got := Region(); got != "eu-west" {
		t.Errorf("Region = %q, want \"eu-west\"", got)
	}
	if got := Replicas(); got != 3 {
		t.Errorf("Replicas = %d, want 3", got)
	}
}

func TestEndpointUsesTheLoadedSettings(t *testing.T) {
	if Endpoint != "db.eu-west.svc" {
		t.Errorf("Endpoint = %q, want \"db.eu-west.svc\"", Endpoint)
	}
}

func TestEndpointIsNotTheFallback(t *testing.T) {
	if Endpoint == "db.unknown.svc" {
		t.Error("Endpoint is the fallback: it was built before the settings existed")
	}
}

func TestEndpointHost(t *testing.T) {
	if got := EndpointHost(); got != "eu-west.svc" {
		t.Errorf("EndpointHost = %q, want \"eu-west.svc\"", got)
	}
}

func TestShardNames(t *testing.T) {
	want := []string{"db.eu-west.svc-0", "db.eu-west.svc-1", "db.eu-west.svc-2"}
	if got := ShardNames(); !slices.Equal(got, want) {
		t.Errorf("ShardNames = %v, want %v", got, want)
	}
}

func TestEndpointAgreesWithRegion(t *testing.T) {
	if want := "db." + Region() + ".svc"; Endpoint != want {
		t.Errorf("Endpoint = %q, want %q: the derived value must match the singleton", Endpoint, want)
	}
}
