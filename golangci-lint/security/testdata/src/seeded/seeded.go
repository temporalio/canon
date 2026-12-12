package seeded

import (
	"math/rand"
	randv2 "math/rand/v2"
	"time"
)

// Seeding from the clock for jitter, workloads or test names has no security
// purpose.
func setup() {
	rand.Seed(time.Now().UnixNano())
	_ = rand.New(rand.NewSource(42))
	_ = randv2.NewPCG(uint64(time.Now().Unix()), 1)
	dbName := rand.New(rand.NewSource(time.Now().UnixNano())).Int63()
	shardKey := struct{ ID int64 }{ID: rand.New(rand.NewSource(1)).Int63()}
	_ = rand.Intn(3)
	_, _ = dbName, shardKey
}

func makeSessionKey() { _ = rand.NewSource(7) } // want `NewSource seeds a random generator by hand for makeSessionKey; use crypto/rand`

func newNonce() {
	_ = rand.New(rand.NewSource(time.Now().UnixNano())) // want `NewSource seeds a random generator by hand for newNonce; use crypto/rand`
}

func other() {
	_ = randv2.NewChaCha8([32]byte{})
	salt := randv2.New(randv2.NewChaCha8([32]byte{})).Uint64() // want `NewChaCha8 seeds a random generator by hand for salt; use crypto/rand`
	_ = salt
}
