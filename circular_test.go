package queue_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/adrianbrad/queue"
)

func TestCircular(t *testing.T) {
	t.Parallel()

	t.Run("CapcaityOptionsOverwritesCapacityParam", testCircularCapacityOptionOverwrites)
	t.Run("ElemsLenGreaterThanCapacity", testCircularElemsLenGreaterThanCapacity)
	t.Run("Get", testCircularGet)
	t.Run("Peek", testCircularPeek)
	t.Run("Offer", testCircularOffer)
	t.Run("OfferOverwriteThenGet", testCircularOfferOverwriteThenGet)
	t.Run("Contains", testCircularContains)
	t.Run("Clear", testCircularClear)
	t.Run("IsEmpty", testCircularIsEmpty)
	t.Run("Reset", testCircularReset)
	t.Run("Iterator", testCircularIterator)
	t.Run("MarshalJSON", testCircularMarshalJSON)
	t.Run("NonPositiveCapacity", testCircularNonPositiveCapacity)
	t.Run("ResetReleasesBeyondInitial", testCircularResetReleasesBeyondInitial)
}

func testCircularResetReleasesBeyondInitial(t *testing.T) {
	t.Parallel()

	type payload struct{ id int }

	var cq *queue.Circular[*payload]

	finalized := make(chan struct{}, 3)

	func() {
		// Capacity 5, 2 initial elems, then offer 3 more. Reset must
		// release the 3 extras; on unfixed code, slots 2..4 still hold
		// them via the backing array.
		cq = queue.NewCircular([]*payload{{id: 1}, {id: 2}}, 5)

		for i := 3; i <= 5; i++ {
			p := &payload{id: i}
			runtime.SetFinalizer(p, func(*payload) {
				finalized <- struct{}{}
			})

			if err := cq.Offer(p); err != nil {
				t.Fatalf("offer: %v", err)
			}
		}

		cq.Reset()
	}()

	deadline := time.After(time.Second)

	count := 0
	for count < 3 {
		runtime.GC() //nolint:revive // explicit GC needed to drive finalizer

		select {
		case <-finalized:
			count++
		case <-deadline:
			runtime.KeepAlive(cq)
			t.Fatalf("only %d/3 extra payloads finalized after Reset", count)
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}

	runtime.KeepAlive(cq)
}

func testCircularNonPositiveCapacity(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		capacity int
	}{
		{name: "Zero", capacity: 0},
		{name: "Negative", capacity: -1},
	}

	for _, tc := range cases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			defer func() {
				p := recover()
				if p == nil {
					t.Fatalf("expected panic for capacity %d", tc.capacity)
				}

				msg, ok := p.(string)
				if !ok || msg != "capacity must be positive" {
					t.Fatalf("expected panic 'capacity must be positive', got %v", p)
				}
			}()

			_ = queue.NewCircular[int](nil, tc.capacity)
		})
	}
}

func testCircularCapacityOptionOverwrites(t *testing.T) {
	t.Parallel()

	circularQueue := queue.NewCircular([]int{}, 1, queue.WithCapacity(2))

	circularQueue.Offer(1)
	circularQueue.Offer(2)

	if circularQueue.Size() != 2 {
		t.Fatalf("expected size to be 2, got %d", circularQueue.Size())
	}
}

func testCircularElemsLenGreaterThanCapacity(t *testing.T) {
	t.Parallel()

	circularQueue := queue.NewCircular([]int{1, 2}, 1)

	if circularQueue.Size() != 1 {
		t.Fatalf("expected size to be 1, got %d", circularQueue.Size())
	}
}

func testCircularGet(t *testing.T) {
	t.Parallel()

	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		elems := []int{4, 1, 2}

		circularQueue := queue.NewCircular(elems, len(elems))

		elem, err := circularQueue.Get()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if elem != 4 {
			t.Fatalf("expected elem to be 4, got %d", elem)
		}

		if circularQueue.Size() != 2 {
			t.Fatalf("expected size to be 2, got %d", circularQueue.Size())
		}
	})

	t.Run("ErrNoElementsAvailable", func(t *testing.T) {
		t.Parallel()

		var elems []int

		circularQueue := queue.NewCircular(elems, 5)

		if _, err := circularQueue.Get(); !errors.Is(err, queue.ErrNoElementsAvailable) {
			t.Fatalf("expected error to be %v, got %v", queue.ErrNoElementsAvailable, err)
		}
	})
}

func testCircularPeek(t *testing.T) {
	t.Parallel()

	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		elems := []int{4, 1, 2}

		circularQueue := queue.NewCircular(elems, len(elems))

		elem, err := circularQueue.Peek()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if elem != 4 {
			t.Fatalf("expected elem to be 4, got %d", elem)
		}

		if circularQueue.Size() != 3 {
			t.Fatalf("expected size to be 3, got %d", circularQueue.Size())
		}
	})

	t.Run("ErrNoElementsAvailable", func(t *testing.T) {
		t.Parallel()

		var elems []int

		circularQueue := queue.NewCircular(elems, 5)

		if _, err := circularQueue.Peek(); !errors.Is(err, queue.ErrNoElementsAvailable) {
			t.Fatalf("expected error to be %v, got %v", queue.ErrNoElementsAvailable, err)
		}
	})
}

func testCircularOffer(t *testing.T) {
	t.Parallel()

	t.Run("SuccessEmptyQueue", func(t *testing.T) {
		var elems []int

		circularQueue := queue.NewCircular(elems, 5)

		err := circularQueue.Offer(1)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		err = circularQueue.Offer(2)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if circularQueue.Size() != 2 {
			t.Fatalf("expected size to be 2, got %d", circularQueue.Size())
		}

		queueElems := circularQueue.Clear()
		expectedElems := []int{1, 2}

		if !reflect.DeepEqual(expectedElems, queueElems) {
			t.Fatalf("expected elements to be %v, got %v", expectedElems, queueElems)
		}
	})

	t.Run("SuccessFullQueue", func(t *testing.T) {
		elems := []int{1, 2, 3, 4}

		circularQueue := queue.NewCircular(elems, 4)

		err := circularQueue.Offer(5)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if circularQueue.Size() != 4 {
			t.Fatalf("expected size to be 4, got %d", circularQueue.Size())
		}

		nextElem, err := circularQueue.Peek()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if nextElem != 2 {
			t.Fatalf("expected next elem to be 2, got %d", nextElem)
		}

		err = circularQueue.Offer(6)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		queueElems := circularQueue.Clear()
		expectedElems := []int{3, 4, 5, 6}

		if !reflect.DeepEqual(expectedElems, queueElems) {
			t.Fatalf("expected elements to be %v, got %v", expectedElems, queueElems)
		}
	})
}

func testCircularOfferOverwriteThenGet(t *testing.T) {
	t.Parallel()

	circularQueue := queue.NewCircular([]int{1, 2, 3}, 3)

	// more overwrites than the capacity, to wrap around
	for elem := 4; elem <= 8; elem++ {
		if err := circularQueue.Offer(elem); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	}

	elem, err := circularQueue.Get()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if elem != 6 {
		t.Fatalf("expected elem to be 6, got %d", elem)
	}

	// there is room again, so nothing is overwritten
	if err := circularQueue.Offer(9); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	queueElems := circularQueue.Clear()
	expectedElems := []int{7, 8, 9}

	if !reflect.DeepEqual(expectedElems, queueElems) {
		t.Fatalf("expected elements to be %v, got %v", expectedElems, queueElems)
	}
}

func testCircularContains(t *testing.T) {
	t.Parallel()

	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		elems := []int{1, 2, 3, 4}

		circularQueue := queue.NewCircular(elems, 4)

		if !circularQueue.Contains(2) {
			t.Fatal("expected elem to be found")
		}
	})

	t.Run("NotFoundAfterGet", func(t *testing.T) {
		t.Parallel()

		elems := []int{1, 2, 3, 4}

		circularQueue := queue.NewCircular(elems, 4)

		_, err := circularQueue.Get()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if circularQueue.Contains(1) {
			t.Fatal("expected elem to not be found")
		}
	})

	t.Run("EmptyQueue", func(t *testing.T) {
		circularQueue := queue.NewCircular([]int{}, 1)

		if circularQueue.Contains(1) {
			t.Fatal("expected elem to not be found")
		}
	})

	t.Run("WrapsAroundBackingArray", func(t *testing.T) {
		t.Parallel()

		// Force the queue to span the array's wrap point so Contains
		// has to walk both the head..end and 0..tail chunks.
		circularQueue := queue.NewCircular([]int{1, 2, 3, 4}, 4)

		// Pop two from the head, push two new at the tail. Logical
		// queue is now [3, 4, 5, 6] but the backing array is
		// [5, 6, 3, 4] with head=2, tail=2.
		_, _ = circularQueue.Get()
		_, _ = circularQueue.Get()

		if err := circularQueue.Offer(5); err != nil {
			t.Fatalf("offer 5: %v", err)
		}

		if err := circularQueue.Offer(6); err != nil {
			t.Fatalf("offer 6: %v", err)
		}

		// 4 lives in the head chunk, 5 lives in the wrapped chunk.
		if !circularQueue.Contains(4) {
			t.Fatal("expected to find 4 in the head chunk")
		}

		if !circularQueue.Contains(5) {
			t.Fatal("expected to find 5 in the wrapped chunk")
		}
	})
}

func testCircularClear(t *testing.T) {
	t.Parallel()

	elems := []int{1, 2, 3, 4}

	circularQueue := queue.NewCircular(elems, 4)

	_, err := circularQueue.Get()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	queueElems := circularQueue.Clear()
	expectedElems := []int{2, 3, 4}

	if !reflect.DeepEqual(expectedElems, queueElems) {
		t.Fatalf("expected elements to be %v, got %v", expectedElems, queueElems)
	}
}

func testCircularIsEmpty(t *testing.T) {
	circularQueue := queue.NewCircular([]int{}, 1)

	if !circularQueue.IsEmpty() {
		t.Fatal("expected queue to be empty")
	}
}

func testCircularReset(t *testing.T) {
	t.Parallel()

	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		elems := []int{1, 2, 3, 4}

		circularQueue := queue.NewCircular(elems, 5)

		err := circularQueue.Offer(5)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		err = circularQueue.Offer(6)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		circularQueue.Reset()

		queueElems := circularQueue.Clear()
		expectedElems := []int{1, 2, 3, 4}

		if !reflect.DeepEqual(expectedElems, queueElems) {
			t.Fatalf("expected elements to be %v, got %v", expectedElems, queueElems)
		}
	})

	t.Run("InitialElemsExceedCapacity", func(t *testing.T) {
		t.Parallel()

		// Capacity is 3 but 5 elements are provided. NewCircular trims the
		// live queue but keeps all 5 as the reset target, so Reset ends up
		// restoring size=5 on a backing array of length 3.
		circularQueue := queue.NewCircular([]int{1, 2, 3, 4, 5}, 3)

		if size := circularQueue.Size(); size != 3 {
			t.Fatalf("expected size to be 3 after construction, got %d", size)
		}

		circularQueue.Reset()

		if size := circularQueue.Size(); size != 3 {
			t.Fatalf("expected size to be 3 after Reset, got %d", size)
		}

		queueElems := circularQueue.Clear()
		expectedElems := []int{1, 2, 3}

		if !reflect.DeepEqual(expectedElems, queueElems) {
			t.Fatalf("expected elements to be %v, got %v", expectedElems, queueElems)
		}
	})
}

func testCircularIterator(t *testing.T) {
	elems := []int{1, 2, 3, 4}

	circularQueue := queue.NewCircular(elems, 5)

	iterCh := circularQueue.Iterator()

	if !circularQueue.IsEmpty() {
		t.Fatal("expected queue to be empty")
	}

	iterElems := make([]int, 0, len(elems))

	for e := range iterCh {
		iterElems = append(iterElems, e)
	}

	if !reflect.DeepEqual(elems, iterElems) {
		t.Fatalf("expected elements to be %v, got %v", elems, iterElems)
	}
}

func testCircularMarshalJSON(t *testing.T) {
	t.Parallel()

	t.Run("HasElements", func(t *testing.T) {
		t.Parallel()

		elems := []int{3, 2, 1}

		q := queue.NewCircular(elems, 4)

		marshaled, err := json.Marshal(q)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		expectedMarshaled := []byte(`[3,2,1]`)
		if !bytes.Equal(expectedMarshaled, marshaled) {
			t.Fatalf("expected marshaled to be %s, got %s", expectedMarshaled, marshaled)
		}
	})

	t.Run("Empty", func(t *testing.T) {
		t.Parallel()

		q := queue.NewCircular[int](nil, 1)

		marshaled, err := json.Marshal(q)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		expectedMarshaled := []byte(`[]`)
		if !bytes.Equal(expectedMarshaled, marshaled) {
			t.Fatalf("expected marshaled to be %s, got %s", expectedMarshaled, marshaled)
		}
	})
}

func BenchmarkCircularQueue(b *testing.B) {
	b.Run("Peek", func(b *testing.B) {
		circularQueue := queue.NewCircular([]int{1}, 1)

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i <= b.N; i++ {
			_, _ = circularQueue.Peek()
		}
	})

	b.Run("Get_Offer", func(b *testing.B) {
		circularQueue := queue.NewCircular([]int{1}, 1)

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i <= b.N; i++ {
			_, _ = circularQueue.Get()

			_ = circularQueue.Offer(1)
		}
	})

	b.Run("Offer", func(b *testing.B) {
		circularQueue := queue.NewCircular[int](nil, 1)

		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i <= b.N; i++ {
			_ = circularQueue.Offer(i)
		}
	})
}
