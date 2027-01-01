package identity

import (
	"sync"
	"testing"
)

// Requests compare names at the same time.
func TestNamesAreSafeToUseAtOnce(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 500 {
				if got := (Name{GivenNames: "Zoë", LastName: "Müller"}).Key(); got != "zoe\x00muller" {
					t.Errorf("Key = %q", got)
					return
				}
				if got := (Name{GivenNames: "ANNA", LastName: "DE VRIES"}).Clean(); got != (Name{GivenNames: "Anna", LastName: "de Vries"}) {
					t.Errorf("Clean = %+v", got)
					return
				}
			}
		})
	}
	wg.Wait()
}
