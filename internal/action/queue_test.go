package action

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/tympollack/dartup-ref/pkg/types"
)

func TestQueueFIFOAndBounds(t *testing.T) {
	q := NewQueue(2)
	p1 := types.PlayerAction{PlayerID: "p1", ActionType: types.ActionFleetMove}
	p2 := types.PlayerAction{PlayerID: "p2", ActionType: types.ActionAttack}
	p3 := types.PlayerAction{PlayerID: "p3", ActionType: types.ActionSpoolDrive}

	if err := q.Enqueue(p1); err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}
	if err := q.Enqueue(p2); err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}
	if err := q.Enqueue(p3); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}

	got1, err := q.Dequeue(context.Background())
	if err != nil || got1.PlayerID != "p1" {
		t.Fatalf("expected p1, got %+v (err=%v)", got1, err)
	}
	got2, err := q.Dequeue(context.Background())
	if err != nil || got2.PlayerID != "p2" {
		t.Fatalf("expected p2, got %+v (err=%v)", got2, err)
	}

	enq, drop, depth := q.Stats()
	if enq != 2 || drop != 1 || depth != 0 {
		t.Fatalf("unexpected stats: enqueued=%d dropped=%d depth=%d", enq, drop, depth)
	}

	q.Close()
	if err := q.Enqueue(p1); !errors.Is(err, ErrQueueClosed) {
		t.Fatalf("expected ErrQueueClosed, got %v", err)
	}
}

func TestQueueConcurrentStatsRaceFree(t *testing.T) {
	q := NewQueue(32)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = q.Enqueue(types.PlayerAction{PlayerID: "p", ActionType: types.ActionFleetMove})
				_, _, _ = q.Stats()
			}
		}()
	}
	wg.Wait()
	enq, drop, _ := q.Stats()
	if enq+drop != 160 {
		t.Fatalf("expected enqueued+dropped=160, got %d", enq+drop)
	}
	q.Close()
}
