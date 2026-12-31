package auth

import (
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoginStateIsValidOnce(t *testing.T) {
	store := newLoginStateStore()
	store.add("state")

	require.False(t, store.consume("another state"))
	require.True(t, store.consume("state"))
	require.False(t, store.consume("state"))
}

func TestLoginStateExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newLoginStateStore()
		store.add("in time")
		store.add("late")
		store.add("abandoned")

		time.Sleep(loginStateTTL - time.Second)
		require.True(t, store.consume("in time"))

		time.Sleep(time.Second)
		require.False(t, store.consume("late"))

		store.add("next")
		require.NotContains(t, store.expiresAt, "abandoned")
	})
}

func TestLoginStatesOfConcurrentSignIns(t *testing.T) {
	store := newLoginStateStore()
	var signIns sync.WaitGroup
	for i := range 50 {
		signIns.Go(func() {
			state := fmt.Sprintf("state-%d", i)
			store.add(state)
			if !store.consume(state) {
				t.Errorf("%s was not accepted", state)
			}
		})
	}
	signIns.Wait()
}
