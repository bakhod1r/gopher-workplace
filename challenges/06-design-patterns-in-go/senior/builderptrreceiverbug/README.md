# The One Value Receiver

**Level:** senior  
**Topic:** 06-design-patterns-in-go — builder

## Context

Requests built in one fluent expression are fine. Requests built across several
statements — the shape every conditional call site ends up with — lose their body:

```go
b := NewBuilder(url)
b.Header("Accept", "application/json")
if payload != "" {
	b.Body(payload)
}
req := b.Build()      // Body is ""
```

The compiler is happy: the method chains, returns a `*Builder`, and looks like
every other setter.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[builderptrreceiverbug.go](builderptrreceiverbug.go). Find it and fix it.

Every setter must mutate the builder it was called on and return that same builder.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
b := NewBuilder("/x")
b.Body("hi")
b.Build()

Want: Body == "hi"
Got:  Body == ""
```

**Example 2:**

```
b := NewBuilder("/x")
b.Body("hi") == b

Want: true
Got:  false      // a different builder came back
```

**Example 3:**

```
Input:  NewBuilder("/x").Method("post").Body("hi").Build()
Output: Request{Method: "POST", Body: "hi"}      // one expression: already works
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | Setters are mutations; a setter that cannot mutate is only pretending to be one. |
| 2 | **Value vs pointer receivers** | A value receiver gets a copy of the struct — writes land on the copy and vanish with the frame. |
| 3 | **Method sets** | Both forms are callable on an addressable `*Builder`, so the mistake compiles and chains. |
| 4 | **Struct copies and slices** | Copying the builder also copies the slice *header*, so the copy shares the backing array — a second, quieter hazard. |
| 5 | **Test shapes** | A single-expression chain hides this completely; the test has to store the builder and call it more than once. |

## Hint

Compare the receiver of `Body` with the receiver of every other setter.

## Validate

```bash
make verify
```
