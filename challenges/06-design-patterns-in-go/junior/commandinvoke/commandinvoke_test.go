package commandinvoke

import "testing"

func TestTurnOn(t *testing.T) {
	l := Light{Level: 7}
	TurnOn{&l}.Execute()
	if want := (Light{On: true, Level: 7}); l != want {
		t.Errorf("light = %+v, want %+v (TurnOn must not touch Level)", l, want)
	}
}

func TestTurnOff(t *testing.T) {
	l := Light{On: true, Level: 90}
	TurnOff{&l}.Execute()
	if want := (Light{}); l != want {
		t.Errorf("light = %+v, want %+v", l, want)
	}
}

func TestSetLevel(t *testing.T) {
	l := Light{}
	SetLevel{&l, 40}.Execute()
	if want := (Light{On: true, Level: 40}); l != want {
		t.Errorf("light = %+v, want %+v (a level above 0 turns the light on)", l, want)
	}
}

func TestSetLevelZeroTurnsOff(t *testing.T) {
	l := Light{On: true, Level: 40}
	SetLevel{&l, 0}.Execute()
	if want := (Light{}); l != want {
		t.Errorf("light = %+v, want %+v (level 0 turns the light off)", l, want)
	}
}

func TestRunExecutesInOrder(t *testing.T) {
	l := Light{}
	var inv Invoker
	got := inv.Run(SetLevel{&l, 40}, TurnOff{&l}, TurnOn{&l})
	if got != 3 {
		t.Errorf("Run returned %d, want 3", got)
	}
	if want := (Light{On: true, Level: 0}); l != want {
		t.Errorf("light = %+v, want %+v (commands run in the order passed)", l, want)
	}
}

func TestRunSkipsNilCommands(t *testing.T) {
	l := Light{}
	var inv Invoker
	if got := inv.Run(nil, TurnOn{&l}, nil); got != 1 {
		t.Errorf("Run returned %d, want 1 (nil commands are skipped, not counted)", got)
	}
	if !l.On {
		t.Error("the non-nil command did not run")
	}
}

func TestRunWithNoCommands(t *testing.T) {
	var inv Invoker
	if got := inv.Run(); got != 0 {
		t.Errorf("Run() = %d, want 0", got)
	}
}

func TestExecutedAccumulates(t *testing.T) {
	l := Light{}
	var inv Invoker
	if got := inv.Executed(); got != 0 {
		t.Fatalf("Executed() on a fresh Invoker = %d, want 0", got)
	}
	inv.Run(TurnOn{&l})
	inv.Run(SetLevel{&l, 10}, TurnOff{&l})
	if got := inv.Executed(); got != 3 {
		t.Errorf("Executed() = %d, want 3 (the total across every Run)", got)
	}
}

func TestCommandsAreReusable(t *testing.T) {
	l := Light{}
	on := TurnOn{&l}
	var inv Invoker
	inv.Run(on, TurnOff{&l}, on)
	if !l.On {
		t.Error("re-running a stored command had no effect; a Command value must be replayable")
	}
}

func TestInvokerIsDecoupledFromLights(t *testing.T) {
	// Any Command works, not just the light ones.
	n := 0
	var inv Invoker
	if got := inv.Run(counter{&n}, counter{&n}); got != 2 {
		t.Errorf("Run returned %d, want 2", got)
	}
	if n != 2 {
		t.Errorf("counter = %d, want 2", n)
	}
}

type counter struct{ n *int }

func (c counter) Execute() { *c.n++ }
