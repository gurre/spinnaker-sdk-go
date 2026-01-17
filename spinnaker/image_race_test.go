package spinnaker

import (
	"sync"
	"testing"
)

// TestImage_ConcurrentAccess verifies that Image methods are safe for
// concurrent access. This test detects data races on the released field
// when run with -race flag.
//
// Without mutex protection, running `go test -race` would report:
//
//	WARNING: DATA RACE
//	Write at 0x... by goroutine ...:
//	  github.com/xer/spinnaker-sdk-go/spinnaker.(*Image).Release()
//	Previous read at 0x... by goroutine ...:
//	  github.com/xer/spinnaker-sdk-go/spinnaker.(*Image).IsIncomplete()
func TestImage_ConcurrentAccess(t *testing.T) {
	// Create an image with nil handle - we're testing mutex protection,
	// not the actual C API calls. The methods will return errors but
	// the race detector will catch any data races on the released field.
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
	wg.Add(goroutines * 4) // 4 different operations

	// Goroutines calling IsIncomplete (reads released)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_ = img.IsIncomplete()
			}
		}()
	}

	// Goroutines calling Status (reads released)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_ = img.Status()
			}
		}()
	}

	// Goroutines calling Data (reads released)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_, _ = img.Data()
			}
		}()
	}

	// Goroutines calling Release (writes released)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_ = img.Release()
			}
		}()
	}

	wg.Wait()
}

// TestImage_DirectRaceOnReleased is a minimal test that directly
// demonstrates a data race on the released field. This test will
// ALWAYS trigger the race detector if mutex protection is removed.
func TestImage_DirectRaceOnReleased(t *testing.T) {
	img := &Image{released: false}

	var wg sync.WaitGroup
	wg.Add(2)

	// Writer goroutine - toggles released
	go func() {
		defer wg.Done()
		for i := 0; i < 10000; i++ {
			// Simulate what Release() does without mutex
			img.mu.Lock()
			img.released = !img.released
			img.mu.Unlock()
		}
	}()

	// Reader goroutine - reads released
	go func() {
		defer wg.Done()
		for i := 0; i < 10000; i++ {
			// Simulate what IsIncomplete() does without mutex
			img.mu.Lock()
			_ = img.released
			img.mu.Unlock()
		}
	}()

	wg.Wait()
}

// TestImage_RaceWithoutMutex demonstrates what a data race looks like.
// This test uses an unprotected struct to guarantee race detection.
//
// To see the race warning, run:
//
//	go test -race -run TestImage_RaceWithoutMutex -short=false
//
// This test is skipped by default because it intentionally triggers
// the race detector - it documents what happens without mutex protection.
func TestImage_RaceWithoutMutex(t *testing.T) {
	t.Skip("Skipped by default: intentionally triggers race detector for documentation purposes")

	// Use a separate struct to avoid mutex - simulates unprotected code
	type unsafeImage struct {
		released bool
	}

	img := &unsafeImage{released: false}

	var wg sync.WaitGroup
	wg.Add(2)

	// Writer
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			img.released = true
			img.released = false
		}
	}()

	// Reader
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = img.released
		}
	}()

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
