# 12 Design Patterns in Go — Topics to Master

Layout: `06-design-patterns-in-go/<level>/<puzzle>/`, **50 puzzles per level**
(junior, middle, senior, staff) — 200 in total.

Each level covers all 20 roadmap patterns with **2 puzzles per pattern**
(40), plus **10 mixed puzzles** that combine two patterns (50 per level).

| Block | Covers | Patterns |
|-------|--------|----------|
| 1 | Creation | functional-options, builder, factory, singleton, object-pool |
| 2 | Behavior injection | strategy, decorator, adapter, proxy, facade |
| 3 | Flow and events | observer, pubsub, chain-of-responsibility, command, state |
| 4 | Structure and lifecycle | iterator, registry, composite, futures-promises, fail-fast |
| 5 | Mixed | exactly two of the above per puzzle |

Junior and middle puzzles are **implement-from-scratch** stubs
(`panic("not implemented")`). Senior and staff puzzles are **planted-bug**
fixes: exactly one bug between the `CHANGE CODE` markers. Staff additionally
carries the difficulty dial — graded tests with an allocation, contention, or
wall-clock ceiling that only the correct implementation meets, and `-race` clean.

Scope law: this is topic 12, so every earlier topic (basics through performance
engineering) is fair game; nothing after it is.

## Pattern puzzles (160)

Two per pattern per level. `✅` = authored.

### 01 Functional options

| Level | Puzzle | Focus |
|-------|--------|-------|
| junior | optserver ✅ | `Option func(*Server)` applied in order, defaults kept |
| junior | optlogger ✅ | options on a logger; zero value stays usable |
| middle | optvalidate ✅ | options returning `error`, first failure aborts construction |
| middle | optgroup ✅ | one option bundling several, applied atomically |
| senior | optaliasbug ✅ | option aliases the caller's slice |
| senior | optdefaultorderbug ✅ | defaults applied after the caller's options |
| staff | optzeroallocbug ✅ | option list merged per call, allocations grow with it |
| staff | optsharedslicebug ✅ | append onto a package-level option slice with spare capacity |

### 02 Builder

| junior | builderquery ✅ | fluent setters, `Build()` returns the value |
| junior | builderpath ✅ | path/URL builder, separators normalised |
| middle | buildererr ✅ | accumulate error in the builder, surface at `Build()` |
| middle | builderdefaults ✅ | unset field vs field set to its zero value |
| senior | builderreusebug ✅ | builder reused after `Build()` leaks previous state |
| senior | builderptrreceiverbug ✅ | value-receiver setters drop every mutation |
| staff | builderclonebug ✅ | shared slice/map field escapes into every built object |
| staff | buildergrowbug ✅ | scratch buffer copied per `Build`, alloc ceiling |

### 03 Strategy

| junior | strategysort ✅ | swap the comparison func without touching the sorter |
| junior | strategyprice ✅ | discount strategies chosen by kind |
| middle | strategyregistry ✅ | pick strategy by key, unknown key errors |
| middle | strategycompose ✅ | combine two strategies into one |
| senior | strategydefaultbug ✅ | nil strategy falls through instead of using the default |
| senior | strategystatebug ✅ | strategy keeps per-call state across calls |
| staff | strategyhotpathbug ✅ | interface call boxes every element, alloc ceiling |
| staff | strategylookupbug ✅ | strategy re-resolved from a map per element |

### 04 Decorator

| junior | decoratelogger ✅ | wrap `io.Writer`, count bytes |
| junior | decoratecount ✅ | counting reader, `EOF` preserved |
| middle | decoratechain ✅ | compose N middlewares, outermost first |
| middle | decorateretry ✅ | retry wrapper with a bounded budget |
| senior | decorateorderbug ✅ | wrappers applied in reverse; retry wraps timeout wrongly |
| senior | decoratedoublewrapbug ✅ | wrapper applied twice, side effects doubled |
| staff | decoratepassthroughbug ✅ | wrapper drops `Flush`/`Close` of the inner type |
| staff | decoratecopybug ✅ | wrapper defeats the `ReadFrom` fast path, throughput ceiling |

### 05 Adapter

| junior | adapterreader ✅ | adapt a custom source to `io.Reader` |
| junior | adapterstringer ✅ | adapt a type to `fmt.Stringer` |
| middle | adapterfuncsig ✅ | func adapter type (`http.HandlerFunc` shape) |
| middle | adapterwriterto ✅ | adapt to `io.WriterTo`, byte count reported |
| senior | adaptereofbug ✅ | adapter returns `(0, nil)` instead of `io.EOF` |
| senior | adaptershortreadbug ✅ | adapter ignores `n < len(p)` |
| staff | adapterbufferbug ✅ | one buffer shared across callers, data race |
| staff | adapteralloccopybug ✅ | fresh buffer allocated per `Read`, alloc ceiling |

### 06 Factory

| junior | factoryshape ✅ | constructor returns an interface by kind |
| junior | factorycodec ✅ | encoder/decoder pair per format |
| middle | factoryerr ✅ | unknown kind returns a typed error, no panic |
| middle | factoryregistryfn ✅ | constructors registered by name |
| senior | factorynilifacebug ✅ | typed nil returned, `!= nil` is true |
| senior | factorysharedinstancebug ✅ | factory hands out one shared instance |
| staff | factorytablebug ✅ | factory map mutated at runtime without a guard |
| staff | factoryreflectbug ✅ | reflection on every create, time ceiling |

### 07 Observer

| junior | observernotify ✅ | register observers, notify in order |
| junior | observertyped ✅ | typed events, wrong type ignored |
| middle | observerunsub ✅ | unsubscribe by handle, no leak |
| middle | observeronce ✅ | one-shot observer detaches itself |
| senior | observermutatebug ✅ | unsubscribing during notify skips an observer |
| senior | observerpanicbug ✅ | one panicking observer kills the notify loop |
| staff | observerslowbug ✅ | one slow observer blocks the notifier |
| staff | observerlockbug ✅ | notify under lock, re-entrant subscribe deadlocks |

### 08 Singleton

| junior | singletonconfig ✅ | `sync.Once` init, one instance |
| junior | singletonclock ✅ | injectable global clock |
| middle | singletonerrinit ✅ | init can fail, retry allowed |
| middle | singletonreset ✅ | test hook resets the instance safely |
| senior | singletondoublebug ✅ | check-then-init race under `-race` |
| senior | singletoninitorderbug ✅ | `init()` reads another package's singleton |
| staff | singletonhotreadbug ✅ | mutex on every read, contention ceiling |
| staff | singletononcecopybug ✅ | `sync.Once` copied by value, init runs twice |

### 09 Iterator

| junior | iterslice | `iter.Seq` over a slice |
| junior | itermap | `iter.Seq2` over a map in sorted key order |
| middle | iterpairs | early `break` respected |
| middle | iterfilter | seq-to-seq pipeline, laziness preserved |
| senior | iterstopbug | `yield` false ignored, iteration continues |
| senior | iterresumebug | seq not restartable, second range yields nothing |
| staff | itertreelazybug ✅ | iterator materialises the whole tree, alloc ceiling |
| staff | iterpullclosebug ✅ | `iter.Pull` stop never called, goroutine leak |

### 10 Facade

| junior | facadeorder | one call fans out to three subsystems |
| junior | facadeinit | subsystems started in dependency order |
| middle | facadeerrwrap | wrap subsystem errors with context |
| middle | facadeshutdown | close in reverse order, all errors joined |
| senior | facadepartialbug | failure mid-flow leaves a subsystem half-applied |
| senior | facadeswallowbug | subsystem error logged, not returned |
| staff | facadeseqbug ✅ | independent subsystem calls serialised, time ceiling |
| staff | facadetimeoutbug ✅ | no per-subsystem deadline, one hang stalls the call |

### 11 Proxy

| junior | proxycount | pass-through proxy counting calls |
| junior | proxyreadonly | proxy rejects mutating calls |
| middle | proxycache | caching proxy, miss then hit |
| middle | proxylazy | subject built on first use only |
| senior | proxystalebug | cached entry never expires |
| senior | proxynegativecachebug ✅ | errors cached forever |
| staff | proxysingleflightbug ✅ | duplicate concurrent misses all hit the origin |
| staff | proxylockstormbug ✅ | global lock on every read, contention ceiling |

### 12 Chain of responsibility

| junior | chainhandlers | first handler that can handle wins |
| junior | chainlogging | handler wraps the rest, order observable |
| middle | chainfallthrough | unhandled request reaches the terminal handler |
| middle | chainbuilder | build a chain from a slice of handlers |
| senior | chainshortcircuitbug | chain keeps walking after a handler answered |
| senior | chainnextnilbug ✅ | last handler calls a nil next, panics |
| staff | chaincontextbug ✅ | chain ignores `ctx.Done()`, runs past cancel |
| staff | chainrebuildbug ✅ | chain rebuilt per request, alloc ceiling |

### 13 Command

| junior | commandinvoke | `Execute()` on command objects |
| junior | commandmacro | one command composed of many |
| middle | commandundo | undo stack, LIFO |
| middle | commandredo | redo cleared by a new command |
| senior | commandundoorderbug ✅ | undo replays in insertion order |
| senior | commandcapturebug ✅ | receiver captured by value, undo restores stale state |
| staff | commandqueuebug ✅ | queued commands executed twice on requeue |
| staff | commandbatchbug ✅ | batch not atomic under concurrency |

### 14 State

| junior | statemachine | explicit transitions, invalid ones rejected |
| junior | statetraffic | cyclic machine, timed transitions |
| middle | stateguard | transition guards plus entry actions |
| middle | stateevents | transition emits an event with from/to |
| senior | statestuckbug ✅ | terminal state accepts a transition it shouldn't |
| senior | statereentrybug ✅ | entry action re-enters the transition |
| staff | stateconcurrentbug ✅ | state read and written without sync, races |
| staff | statetablebug ✅ | transition table rebuilt per event, alloc ceiling |

### 15 Object pool

| junior | poolbuffer | `sync.Pool` get/put a `[]byte` |
| junior | poolworker | fixed-size pool of reusable workers |
| middle | poolreset ✅ | reset the object before reuse |
| middle | poolbounded ✅ | bounded pool, `Get` blocks when empty |
| senior | poolresetbug ✅ | pooled object returned dirty, leaks prior data |
| senior | poolputnilbug ✅ | nil or foreign object put back, panics on reuse |
| staff | poolretaingrowbug ✅ | oversized objects retained, memory ceiling |
| staff | poolescapebug ✅ | pooled object escapes per `Get`, defeating the pool |

### 16 Pub/sub

| junior | pubsubtopics | publish to a topic, subscribers receive |
| junior | pubsubcount | subscriber count per topic |
| middle | pubsubclose ✅ | closing the broker closes every subscriber channel once |
| middle | pubsubbuffer ✅ | buffered subscriber, backpressure policy explicit |
| senior | pubsubdropbug ✅ | slow subscriber blocks the publisher instead of dropping |
| senior | pubsubunsubbug ✅ | unsubscribe leaves the channel in the topic map |
| staff | pubsubfanoutbug ✅ | send on a closed channel under concurrent unsubscribe |
| staff | pubsubbroadcastbug ✅ | serial send under lock, time ceiling |

### 17 Futures and promises

| junior | futurevalue | future resolves once, `Get` blocks |
| junior | futuredone | non-blocking `IsDone` |
| middle | futureerr ✅ | future carries `(T, error)` |
| middle | futureall ✅ | wait for N futures, first error wins |
| senior | futuredoubleresolvebug ✅ | second resolve panics on a closed channel |
| senior | futurenilzerobug ✅ | zero-value future blocks forever |
| staff | futurectxbug ✅ | `Get` ignores the context deadline, goroutine leaks |
| staff | futurechainbug ✅ | chained future spawns a goroutine per `Get` |

### 18 Registry

| junior | registryregister | register and look up by name |
| junior | registrylist | names returned sorted |
| middle | registrydup | duplicate registration errors |
| middle | registryunregister ✅ | unregister, lookup then misses |
| senior | registryinitorderbug ✅ | `init()` registration order assumed |
| senior | registrymutatebug ✅ | returned map aliases the registry's own |
| staff | registryrwbug ✅ | map read under the write lock, contention ceiling |
| staff | registryallocbug ✅ | sorted slice rebuilt per lookup |

### 19 Composite

| junior | compositesize | tree of files and dirs, total size |
| junior | compositecount | count leaves and nodes separately |
| middle | compositevisit ✅ | visitor walks the composite uniformly |
| middle | compositefind ✅ | look up a node by path |
| senior | compositecyclebug ✅ | cyclic child link makes the walk infinite |
| senior | compositeleafbug ✅ | `Add` on a leaf silently succeeds |
| staff | compositedepthbug ✅ | recursion blows the stack on deep trees |
| staff | compositewalkallocbug ✅ | path string rebuilt per node, O(n²) |

### 20 Fail fast

| junior | failfastvalidate | validate config up front, errors aggregated |
| junior | failfastrequired | refuse a zero-value required field |
| middle | failfastdeps | refuse to start when a dependency is missing |
| middle | failfasttimeout ✅ | deadline applied at entry, not per step |
| senior | failfastlatebug ✅ | error detected but surfaced after side effects |
| senior | failfastretrybug ✅ | a fatal error is retried |
| staff | failfastbreakerbug ✅ | breaker never opens under sustained failure |
| staff | failfasthalfopenbug ✅ | half-open lets every request through |

## Mixed puzzles (40)

Exactly two patterns per puzzle; the README names both under **Topics to Master**.
Pairs are unique across the block.

### Junior (10)

| Puzzle | Patterns |
|--------|----------|
| optbuildermix | functional-options + builder |
| builderstrategymix | builder + strategy |
| strategydecoratemix | strategy + decorator |
| decorateadaptermix | decorator + adapter |
| adapterfactorymix | adapter + factory |
| factoryobservermix | factory + observer |
| observersingletonmix | observer + singleton |
| singletonitermix | singleton + iterator |
| iterfacademix | iterator + facade |
| facadeproxymix | facade + proxy |

### Middle (10)

| proxychainmix | proxy + chain-of-responsibility |
| chaincommandmix | chain-of-responsibility + command |
| commandstatemix | command + state |
| statepoolmix | state + object-pool |
| poolpubsubmix | object-pool + pub/sub |
| pubsubfuturemix | pub/sub + futures |
| futureregistrymix | futures + registry |
| registrycompositemix | registry + composite |
| compositefailfastmix | composite + fail-fast |
| failfastoptmix | fail-fast + functional-options |

### Senior (10, planted bugs)

| optstrategybug | options + strategy — strategy option captured before defaults |
| builderdecoratebug | builder + decorator — wrapper built from a mutated builder |
| strategyadapterbug | strategy + adapter — adapter loses the strategy on re-wrap |
| decoratefactorybug | decorator + factory — factory wraps an already-wrapped product |
| adapterobserverbug | adapter + observer — adapted source notifies before the read completes |
| factorysingletonbug | factory + singleton — per-kind singleton keyed after normalisation |
| observeriterbug | observer + iterator — notify mutates the collection mid-range |
| singletonfacadebug | singleton + facade — facade caches a subsystem built pre-init |
| iterproxybug | iterator + proxy — cached seq replayed after exhaustion |
| facadechainbug | facade + chain — facade restarts the chain on retry |

### Staff (10, planted bugs, graded on scale)

| proxycommandbug | proxy + command — cached command re-executed, side effects doubled |
| chainstatebug | chain + state — handler transitions state without sync, races |
| commandpoolbug | command + pool — command retains a pooled buffer after `Put` |
| statepubsubbug | state + pub/sub — transition published under lock, deadlocks |
| poolfuturebug | pool + futures — object returned to the pool before the future resolves |
| pubsubregistrybug | pub/sub + registry — topic map copied per publish, alloc ceiling |
| futurecompositebug | futures + composite — one goroutine per node, unbounded fan-out |
| registryfailfastbug | registry + fail-fast — missing entry falls back instead of failing |
| compositeoptbug | composite + options — depth-limit option unenforced, stack ceiling |
| failfastbuilderbug | fail-fast + builder — invalid build surfaced only at first use |
