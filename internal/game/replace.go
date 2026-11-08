package game

import (
	"errors"
	"os"
	"runtime"
	"syscall"
	"time"
)

// Windows readers (including indexers) can temporarily deny replacement.
// Retry only these bounded transient errors, retaining the original save on failure.
func replaceStateFile(from, to string) error {
	var err error
	for attempt := 0; attempt < 8; attempt++ {
		err = os.Rename(from, to)
		if err == nil {
			return nil
		}
		if runtime.GOOS != "windows" || (!os.IsPermission(err) && !errors.Is(err, syscall.Errno(32))) {
			return err
		}
		if attempt < 7 {
			time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond)
		}
	}
	return err
}
