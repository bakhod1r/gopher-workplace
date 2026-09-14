package poolresetbug

import "testing"

func TestResetClearsBody(t *testing.T) {
	r := &Request{Body: append(make([]byte, 0, 64), "payload"...)}

	r.Reset()

	if len(r.Body) != 0 {
		t.Errorf("len(Body) = %d, want 0", len(r.Body))
	}
	if cap(r.Body) != 64 {
		t.Errorf("cap(Body) = %d, want 64: the capacity is what pooling is for", cap(r.Body))
	}
}

func TestResetClearsTenant(t *testing.T) {
	r := &Request{TenantID: "acme"}

	r.Reset()

	if r.TenantID != "" {
		t.Errorf("TenantID = %q, want empty", r.TenantID)
	}
}

func TestResetClearsTrace(t *testing.T) {
	r := &Request{Trace: []string{"db.query", "cache.get"}}

	r.Reset()

	if len(r.Trace) != 0 {
		t.Errorf("Trace = %v, want empty", r.Trace)
	}
}

func TestResetClearsHeaders(t *testing.T) {
	r := &Request{}
	r.AddHeader("authorization", "Bearer secret")

	r.Reset()

	if len(r.Headers) != 0 {
		t.Errorf("Headers = %v, want empty: credentials must not survive a reset", r.Headers)
	}
}

func TestResetIsIdempotent(t *testing.T) {
	r := &Request{TenantID: "acme"}
	r.AddHeader("x", "1")

	r.Reset()
	r.Reset()

	if r.TenantID != "" || len(r.Headers) != 0 {
		t.Errorf("second Reset changed the request: %+v", r)
	}
}

func TestGetAllocatesWhenEmpty(t *testing.T) {
	p := NewPool()

	if r := p.Get(); r == nil {
		t.Fatal("Get returned nil")
	}
	if p.Created() != 1 {
		t.Errorf("Created = %d, want 1", p.Created())
	}
}

func TestPutThenGetReuses(t *testing.T) {
	p := NewPool()
	r := p.Get()

	p.Put(r)

	if again := p.Get(); again != r {
		t.Error("Get did not reuse the parked request")
	}
	if p.Created() != 1 {
		t.Errorf("Created = %d, want 1: reuse must not allocate", p.Created())
	}
}

func TestReusedRequestIsClean(t *testing.T) {
	p := NewPool()

	first := p.Get()
	first.TenantID = "acme"
	first.Body = append(first.Body, "payload"...)
	first.AddHeader("authorization", "Bearer acme-secret")
	first.Trace = append(first.Trace, "db.query")
	p.Put(first)

	second := p.Get()

	if second.TenantID != "" {
		t.Errorf("TenantID = %q, want empty", second.TenantID)
	}
	if len(second.Body) != 0 {
		t.Errorf("Body = %q, want empty", second.Body)
	}
	if len(second.Trace) != 0 {
		t.Errorf("Trace = %v, want empty", second.Trace)
	}
	if len(second.Headers) != 0 {
		t.Errorf("Headers = %v, want empty", second.Headers)
	}
}

func TestCredentialsDoNotCrossTenants(t *testing.T) {
	p := NewPool()

	p.Handle(func(r *Request) {
		r.TenantID = "acme"
		r.AddHeader("authorization", "Bearer acme-secret")
	})

	var leaked string
	p.Handle(func(r *Request) {
		r.TenantID = "globex"
		leaked = r.Headers["authorization"]
	})

	if leaked != "" {
		t.Errorf("globex saw %q: one tenant's credentials reached another request", leaked)
	}
}

func TestHeadersAreUsableAfterReuse(t *testing.T) {
	p := NewPool()
	p.Handle(func(r *Request) { r.AddHeader("a", "1") })

	p.Handle(func(r *Request) {
		r.AddHeader("b", "2")
		if r.Headers["b"] != "2" {
			t.Errorf("Headers[b] = %q, want 2: a reused request must still accept headers", r.Headers["b"])
		}
		if len(r.Headers) != 1 {
			t.Errorf("Headers = %v, want just the new one", r.Headers)
		}
	})
}

func TestBodyCapacitySurvivesTheCycle(t *testing.T) {
	p := NewPool()
	r := p.Get()
	r.Body = append(r.Body, make([]byte, 1024)...)
	grown := cap(r.Body)
	p.Put(r)

	if back := p.Get(); cap(back.Body) != grown {
		t.Errorf("cap = %d, want %d: reuse must keep the grown capacity", cap(back.Body), grown)
	}
}

func TestPutNilIsIgnored(t *testing.T) {
	p := NewPool()

	p.Put(nil)

	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0", p.Idle())
	}
}

func TestHandleReturnsOnPanic(t *testing.T) {
	p := NewPool()

	func() {
		defer func() { _ = recover() }()
		p.Handle(func(r *Request) {
			r.AddHeader("authorization", "Bearer secret")
			panic("boom")
		})
	}()

	if p.Idle() != 1 {
		t.Fatalf("Idle = %d, want 1", p.Idle())
	}
	if r := p.Get(); len(r.Headers) != 0 {
		t.Errorf("Headers = %v, want empty: a panicking request must not leak either", r.Headers)
	}
}

func TestManySequentialRequestsReuseOneObject(t *testing.T) {
	p := NewPool()

	for i := range 100 {
		p.Handle(func(r *Request) {
			r.TenantID = "t"
			r.AddHeader("seq", string(rune('a'+i%26)))
		})
	}

	if p.Created() != 1 {
		t.Errorf("Created = %d, want 1", p.Created())
	}
}
