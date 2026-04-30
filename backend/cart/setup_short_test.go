//go:build !integration

package cart_test

import "github.com/sharthak1705/go-ecommerce/backend/cart/adapter"

func init() {
	storage = adapter.NewInMemory()
}
