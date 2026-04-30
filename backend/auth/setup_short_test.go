//go:build !integration

package auth_test

import "github.com/sharthak1705/go-ecommerce/backend/auth/adapter"

func init() {
	authStorage = adapter.NewInMemoryAuthStorage()
	sessStorage = adapter.NewInMemorySessionStorage()
}
