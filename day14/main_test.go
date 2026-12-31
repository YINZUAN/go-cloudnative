package main

import "testing"

func TestRunPool(t *testing.T) {
	tasks := []Task{{ID: 1, Value: 1}, {ID: 2, Value: 2}, {ID: 3, Value: -3}}
	results := runPool(2, tasks)
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	sum, errs := 0, 0
	for _, r := range results {
		if r.Err != nil {
			errs++
			continue
		}
		sum += r.Output
	}
	if sum != 5 || errs != 1 {
		t.Errorf("sum=%d errs=%d, want sum=5 errs=1", sum, errs)
	}
}

func TestRunPoolEmpty(t *testing.T) {
	results := runPool(3, nil)
	if len(results) != 0 {
		t.Errorf("got %d results, want 0", len(results))
	}
}