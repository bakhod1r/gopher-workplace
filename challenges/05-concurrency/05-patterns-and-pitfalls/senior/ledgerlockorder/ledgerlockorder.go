// Package ledgerlockorder — Gopher Workplace challenge.
package ledgerlockorder

import "sync"

// Transfer moves money between two ledger accounts.
type Transfer struct {
	From  string
	To    string
	Cents int
}

// ApplyTransfers applies every transfer concurrently. Each account has its own
// mutex and a transfer holds both accounts' locks while it posts, so no other
// transfer can observe one leg of it.
//
// audit is called once the first of the two locks is held and before the second
// is taken. The returned map is the net movement per account.
//
// Examples:
//
//	ApplyTransfers(["a" "b"], [{a b 100}], audit)             => {a:-100 b:100}
//	ApplyTransfers(["a" "b"], [{a b 100} {b a 100}], audit)   => {a:0 b:0}
//	ApplyTransfers(["a" "b"], nil, audit)                     => {a:0 b:0}
func ApplyTransfers(accounts []string, transfers []Transfer, audit func(Transfer)) map[string]int {
	locks := make(map[string]*sync.Mutex, len(accounts))
	balances := make(map[string]int, len(accounts))
	for _, a := range accounts {
		locks[a] = &sync.Mutex{}
		balances[a] = 0
	}

	var post sync.Mutex
	var wg sync.WaitGroup
	for _, t := range transfers {
		wg.Add(1)
		go func(t Transfer) {
			defer wg.Done()

			// CHANGE CODE BELOW THIS LINE
			first, second := locks[t.From], locks[t.To]
			// CHANGE CODE ABOVE THIS LINE

			first.Lock()
			audit(t)
			second.Lock()

			post.Lock()
			balances[t.From] -= t.Cents
			balances[t.To] += t.Cents
			post.Unlock()

			second.Unlock()
			first.Unlock()
		}(t)
	}
	wg.Wait()

	return balances
}
