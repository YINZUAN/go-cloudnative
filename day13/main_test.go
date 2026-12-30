package main

import (
	"reflect"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{1, 2, 3},
		{0, 0, 0},
		{-1, 1, 0},
	}
	for _, tt := range tests {
		got := add(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("add(%d,%d) =%d,want %d", tt.a, tt.b, got, tt.want)
		}
	}

}

func TestDivide(t *testing.T) {
	tests := []struct {
		x, y, want float64
		wantErr    bool
	}{
		{10, 2, 5, false},
		{10, 0, 0, true},
	}
	for _, tt := range tests {
		got, err := divide(tt.x, tt.y)
		if tt.wantErr {
			if err == nil {
				t.Errorf("divide(%v,%v)want error,got nil", tt.x, tt.y)
			}
			continue
		}
		if err != nil {
			t.Errorf("divide(%v,%v) unexpected error: %v", tt.x, tt.y, err)
		}
		if got != tt.want {
			t.Errorf("divide(%v,%v)=%v,want %v", tt.x, tt.y, got, tt.want)
		}
	}

}

func TestCountLevels(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  map[string]int
	}{
		{"normal", []string{"INFO", "ERROR", "INFO"}, map[string]int{"INFO": 2, "ERROR": 1}},
		{"empty", []string{}, map[string]int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countLevels(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("countLevels(%v)=%v,want %v", tt.input, got, tt.want)
			}
		})
	}
}

func BenchmarkConcatPlus(b *testing.B) {
	for i := 0; i < b.N; i++ {
		concatPlus(1000)
	}
}

func BenchmarkConcatBuilder(b *testing.B) {
	for i := 0; i < b.N; i++ {
		concatBuilder(1000)
	}
}
