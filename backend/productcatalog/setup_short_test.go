//go:build !integration

package productcatalog_test

import (
	"github.com/sharthak1705/go-ecommerce/backend/productcatalog"
)

func init() {
	storage = productcatalog.NewInMemory()
}
