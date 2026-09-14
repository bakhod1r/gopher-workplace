// Package registryregister — Gopher Workplace challenge.
package registryregister

// Plugin is the value stored in the registry.
type Plugin struct {
	Name    string
	Version int
}

// Registry maps a name to the plugin registered under it.
//
// The zero Registry is ready to use: a fresh `var r Registry` accepts a
// Register call without any further setup.
type Registry struct {
	plugins map[string]*Plugin
}

// Register stores p under name, replacing whatever was registered under that
// name before. A nil p is ignored, and so is an empty name.
//
// Examples:
//
//	var r Registry
//	r.Register("gzip", &Plugin{Name: "gzip", Version: 1})
//	r.Register("gzip", &Plugin{Name: "gzip", Version: 2})  // now version 2
func (r *Registry) Register(name string, p *Plugin) {
	// TODO(candidate): store p under name, creating the map on first use.
	panic("not implemented")
}

// Lookup returns the plugin registered under name and whether it was found.
// A miss returns (nil, false).
//
// Examples:
//
//	r.Lookup("gzip")     => &Plugin{"gzip", 2}, true
//	r.Lookup("brotli")   => nil, false
func (r *Registry) Lookup(name string) (*Plugin, bool) {
	// TODO(candidate): report the plugin and whether the name was registered.
	panic("not implemented")
}

// Len reports how many names are registered.
//
// Examples:
//
//	var r Registry
//	r.Len()  => 0
func (r *Registry) Len() int {
	// TODO(candidate): report the number of registered names.
	panic("not implemented")
}
