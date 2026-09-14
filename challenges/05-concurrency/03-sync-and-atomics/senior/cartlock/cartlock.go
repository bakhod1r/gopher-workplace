// Package cartlock — Gopher Workplace challenge.
package cartlock

import (
	"errors"
	"sync"
)

// Errors returned by Add.
var (
	ErrBadQuantity = errors.New("cartlock: quantity must be positive")
	ErrCheckedOut  = errors.New("cartlock: cart is checked out")
)

// Item is one line in the basket.
type Item struct {
	SKU string
	Qty int
}

// Cart is a shopping basket. The storefront and the mobile app both mutate it
// concurrently, and once checkout starts the basket is frozen.
type Cart struct {
	mu       sync.Mutex
	items    []Item
	checkout bool
}

// NewCart returns an empty cart.
func NewCart() *Cart {
	return &Cart{}
}

// Add appends a line to the basket. It refuses non-positive quantities and
// refuses to touch a basket that is already checking out.
//
// Examples:
//
//	c.Add(Item{"sku-1", 2})            => <nil>
//	c.Add(Item{"sku-1", 0})            => ErrBadQuantity
//	c.Checkout(); c.Add(Item{"s", 1})  => ErrCheckedOut
func (c *Cart) Add(item Item) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if item.Qty <= 0 {
		return ErrBadQuantity
	}
	// CHANGE CODE BELOW THIS LINE
	if c.checkout {
		c.mu.Unlock()
		return ErrCheckedOut
	}
	// CHANGE CODE ABOVE THIS LINE
	c.items = append(c.items, item)
	return nil
}

// Checkout freezes the basket.
func (c *Cart) Checkout() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checkout = true
}

// Count returns the number of lines in the basket.
func (c *Cart) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// Units returns the total quantity across all lines.
func (c *Cart) Units() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	total := 0
	for _, it := range c.items {
		total += it.Qty
	}
	return total
}
