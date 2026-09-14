package failfastvalidate

import (
	"errors"
	"strings"
	"testing"
)

func valid() Config {
	return Config{Name: "api", Port: 8080, Workers: 4, Endpoint: "https://api.internal"}
}

func TestValidConfigPasses(t *testing.T) {
	if err := Validate(valid()); err != nil {
		t.Errorf("Validate(valid) = %v, want nil", err)
	}
}

func TestEachRuleFiresOnItsOwn(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
		want   error
	}{
		{"empty name", func(c *Config) { c.Name = "" }, ErrMissingName},
		{"zero port", func(c *Config) { c.Port = 0 }, ErrBadPort},
		{"negative port", func(c *Config) { c.Port = -1 }, ErrBadPort},
		{"port too large", func(c *Config) { c.Port = 65536 }, ErrBadPort},
		{"zero workers", func(c *Config) { c.Workers = 0 }, ErrNoWorkers},
		{"plain http", func(c *Config) { c.Endpoint = "http://api.internal" }, ErrBadEndpoint},
		{"empty endpoint", func(c *Config) { c.Endpoint = "" }, ErrBadEndpoint},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := valid()
			tt.mutate(&c)

			err := Validate(c)
			if err == nil {
				t.Fatalf("Validate(%+v) = nil, want %v", c, tt.want)
			}
			if !errors.Is(err, tt.want) {
				t.Errorf("Validate(%+v) = %v, want an error matching %v", c, err, tt.want)
			}
		})
	}
}

func TestBoundaryPortsAreAccepted(t *testing.T) {
	for _, port := range []int{1, 65535} {
		c := valid()
		c.Port = port
		if err := Validate(c); err != nil {
			t.Errorf("Validate(port=%d) = %v, want nil", port, err)
		}
	}
}

func TestEveryFailureIsReportedAtOnce(t *testing.T) {
	c := Config{Name: "", Port: 0, Workers: 0, Endpoint: "ftp://x"}

	err := Validate(c)
	if err == nil {
		t.Fatal("Validate(all-invalid) = nil, want four joined failures")
	}

	for _, want := range []error{ErrMissingName, ErrBadPort, ErrNoWorkers, ErrBadEndpoint} {
		if !errors.Is(err, want) {
			t.Errorf("joined error %v does not match %v: every broken rule must be reported, not just the first", err, want)
		}
	}
}

func TestFailuresAreReportedInFieldOrder(t *testing.T) {
	c := Config{Name: "", Port: 0, Workers: 0, Endpoint: "ftp://x"}

	err := Validate(c)
	if err == nil {
		t.Fatal("Validate(all-invalid) = nil, want four joined failures")
	}

	msg := err.Error()
	prev := -1
	for _, want := range []error{ErrMissingName, ErrBadPort, ErrNoWorkers, ErrBadEndpoint} {
		i := strings.Index(msg, want.Error())
		if i < 0 {
			t.Fatalf("message %q is missing %q", msg, want.Error())
		}
		if i < prev {
			t.Errorf("message %q lists the failures out of field order", msg)
		}
		prev = i
	}
}
