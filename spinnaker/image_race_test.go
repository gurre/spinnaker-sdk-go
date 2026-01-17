package spinnaker

import (
	"sync"
	"testing"
)

// TestImage_ConcurrentAccess verifies that Image methods are safe for
// concurrent access. This test detects data races on the released field
// when run with -race flag.
//
// Without mutex protection in the Image methods, running `go test -race`
// would report a DATA RACE between the write in setReleasedForTest and
// the reads in IsIncomplete/Status/Data methods.
func TestImage_ConcurrentAccess(t *testing.T) {
	img := &Image{
		width:       640,
		height:      480,
		stride:      640,
		pixelFormat: PixelFormatMono8,
		released:    false,
	}

	const goroutines = 50
	const iterations = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines * 4) // 3 readers + 1 writer group

	// Goroutines calling IsIncomplete (reads released under mutex)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_ = img.IsIncomplete()
			}
		}()
	}

	// Goroutines calling Status (reads released under mutex)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_ = img.Status()
			}
		}()
	}

	// Goroutines calling Data (reads released under mutex)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_, _ = img.Data()
			}
		}()
	}

	// Writer goroutines - toggle released field under mutex
	// This simulates what Release() does when the C call succeeds.
	// Since we have nil handle, Release() never writes released=true,
	// so we must write it directly to test the race condition.
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				img.mu.Lock()
				img.released = !img.released
				img.mu.Unlock()
			}
		}()
	}

	wg.Wait()
}

// TestImage_ConcurrentRelease verifies that concurrent Release calls
// are properly serialized. With a nil handle, the C API call fails
// before setting released=true, so all calls return errors.
// The important thing is no data race occurs.
func TestImage_ConcurrentRelease(t *testing.T) {
	img := &Image{
		width:       640,
		height:      480,
		stride:      640,
		pixelFormat: PixelFormatMono8,
		released:    false,
	}

	const goroutines = 100
	var wg sync.WaitGroup
	wg.Add(goroutines)

	alreadyClosedCount := 0
	otherErrorCount := 0
	var mu sync.Mutex

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			err := img.Release()
			mu.Lock()
			if err == ErrAlreadyClosed {
				alreadyClosedCount++
			} else if err != nil {
				otherErrorCount++
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	// With nil handle, all Release calls fail with C API error (not ErrAlreadyClosed)
	// because the C call fails before we set released=true.
	// The test passes if no data race is detected by -race flag.
	t.Logf("ErrAlreadyClosed: %d, other errors: %d", alreadyClosedCount, otherErrorCount)
}

// TestImage_ReleaseIdempotent verifies that Release returns ErrAlreadyClosed
// on subsequent calls after the first.
func TestImage_ReleaseIdempotent(t *testing.T) {
	img := &Image{
		width:       640,
		height:      480,
		stride:      640,
		pixelFormat: PixelFormatMono8,
		released:    true, // Pre-released
	}

	err := img.Release()
	if err != ErrAlreadyClosed {
		t.Errorf("Release() on released image = %v, want ErrAlreadyClosed", err)
	}
}

// TestImage_MethodsAfterRelease verifies that methods return appropriate
// errors or values after the image is released.
func TestImage_MethodsAfterRelease(t *testing.T) {
	img := &Image{
		width:       640,
		height:      480,
		stride:      640,
		pixelFormat: PixelFormatMono8,
		released:    true,
	}

	// IsIncomplete returns true for released images
	if !img.IsIncomplete() {
		t.Error("IsIncomplete() should return true for released image")
	}

	// Status returns UnknownError for released images
	if img.Status() != ImageStatusUnknownError {
		t.Errorf("Status() = %v, want ImageStatusUnknownError", img.Status())
	}

	// Data returns ErrAlreadyClosed for released images
	_, err := img.Data()
	if err != ErrAlreadyClosed {
		t.Errorf("Data() error = %v, want ErrAlreadyClosed", err)
	}

	// DataUnsafe returns ErrAlreadyClosed for released images
	_, err = img.DataUnsafe()
	if err != ErrAlreadyClosed {
		t.Errorf("DataUnsafe() error = %v, want ErrAlreadyClosed", err)
	}

	// ToGray returns ErrAlreadyClosed for released images
	_, err = img.ToGray()
	if err != ErrAlreadyClosed {
		t.Errorf("ToGray() error = %v, want ErrAlreadyClosed", err)
	}

	// ToGray16 returns ErrAlreadyClosed for released images
	_, err = img.ToGray16()
	if err != ErrAlreadyClosed {
		t.Errorf("ToGray16() error = %v, want ErrAlreadyClosed", err)
	}

	// ToRGBA returns ErrAlreadyClosed for released images
	_, err = img.ToRGBA()
	if err != ErrAlreadyClosed {
		t.Errorf("ToRGBA() error = %v, want ErrAlreadyClosed", err)
	}

	// ToNRGBA returns ErrAlreadyClosed for released images
	_, err = img.ToNRGBA()
	if err != ErrAlreadyClosed {
		t.Errorf("ToNRGBA() error = %v, want ErrAlreadyClosed", err)
	}
}
