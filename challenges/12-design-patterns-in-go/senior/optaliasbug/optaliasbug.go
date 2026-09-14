// Package optaliasbug — Gopher Workplace challenge.
package optaliasbug

// Job is the configured result of New.
type Job struct {
	Name string
	Tags []string
	Env  map[string]string
}

// Option customises a Job during construction.
type Option func(*Job)

// WithName sets the job name.
func WithName(name string) Option {
	return func(j *Job) { j.Name = name }
}

// WithTags replaces the job's tags with a copy of tags. The caller keeps
// ownership of the slice it passed and may reuse or mutate it afterwards
// without affecting the built Job.
func WithTags(tags ...string) Option {
	// CHANGE CODE BELOW THIS LINE
	return func(j *Job) {
		j.Tags = tags
	}
	// CHANGE CODE ABOVE THIS LINE
}

// WithEnv adds one environment entry, leaving earlier entries in place.
func WithEnv(key, value string) Option {
	return func(j *Job) {
		if j.Env == nil {
			j.Env = make(map[string]string)
		}
		j.Env[key] = value
	}
}

// New builds a Job from the defaults, then applies every option in order.
//
// Examples:
//
//	New(WithName("build"))            => Job{Name: "build"}
//	New(WithTags("a", "b"))           => Job{Tags: ["a" "b"]}
//	New(WithEnv("K", "1"))            => Job{Env: {"K": "1"}}
func New(opts ...Option) *Job {
	j := &Job{Name: "job"}
	for _, opt := range opts {
		opt(j)
	}
	return j
}
