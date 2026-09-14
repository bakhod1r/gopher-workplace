// Package builderclonebug — Gopher Workplace challenge.
package builderclonebug

// Pipeline is the built product.
type Pipeline struct {
	Name   string
	Stages []string
	Env    map[string]string
}

// Builder accumulates a Pipeline.
//
// A shared "template" builder is configured once at start-up and then cloned per
// request, so every worker can extend its own copy concurrently.
type Builder struct {
	name   string
	stages []string
	env    map[string]string
}

// NewBuilder returns an empty builder.
func NewBuilder() *Builder {
	return &Builder{env: make(map[string]string)}
}

// Name sets the pipeline name.
func (b *Builder) Name(n string) *Builder {
	b.name = n
	return b
}

// Stage appends one stage.
func (b *Builder) Stage(s string) *Builder {
	b.stages = append(b.stages, s)
	return b
}

// Env sets one environment entry.
func (b *Builder) Env(key, value string) *Builder {
	if b.env == nil {
		b.env = make(map[string]string)
	}
	b.env[key] = value
	return b
}

// Clone returns an independent copy of the builder. Writes to the clone must
// never be observable through the original, or through any other clone — the
// template is shared across goroutines and is only ever read after start-up.
func (b *Builder) Clone() *Builder {
	// CHANGE CODE BELOW THIS LINE
	clone := *b
	return &clone
	// CHANGE CODE ABOVE THIS LINE
}

// Build renders the pipeline. The returned Pipeline owns its stages and env.
func (b *Builder) Build() Pipeline {
	env := make(map[string]string, len(b.env))
	for k, v := range b.env {
		env[k] = v
	}
	return Pipeline{
		Name:   b.name,
		Stages: append([]string(nil), b.stages...),
		Env:    env,
	}
}
