package game

import (
	"crypto/sha256"
	"fmt"
)

// The seed derives from the server-generated secret player token, never from client time.
func harvestSeed(token string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("xiantu-harvest:"+token)))
}

// A persisted seed and counter make retries, offline batches and restarts agree.
// The low bit is unbiased for the prototype's four equally likely integer yields (3 through 6).
func harvestYield(p *playerState) int64 {
	draw := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", p.HarvestSeed, p.HarvestRolls)))
	p.HarvestRolls++
	return 3 + int64(draw[0]&3)
}
