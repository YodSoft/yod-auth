package memstore_test

import (
	"testing"
	"time"

	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

func TestConformance(t *testing.T) {
	authtest.Run(t, func(_ *testing.T, now func() time.Time) store.Store {
		return memstore.New(now)
	})
}
