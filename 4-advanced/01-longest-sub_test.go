package advanced

import (
	"errors"
	"reflect"
	"testing"
)

func Test_longestSubsequence(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		a       string
		b       string
		want    string
		wantErr bool
		err     error
	}{
		{a: "", b: "", want: "", wantErr: true, err: ErrInputStringEmpty},
		{a: "dog", b: "cat", want: "", wantErr: false, err: nil},
		{a: "octopus", b: "doctor", want: "octo", wantErr: false, err: nil},
		{a: "car race", b: "racecar", want: "race", wantErr: false, err: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := longestSubsequence(tt.a, tt.b)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("longestSubsequence() failed: %v", gotErr)
				}
				if !errors.Is(gotErr, tt.err) {
					t.Fatalf("error (%s) type (%T) was not type expected (%T)", gotErr, gotErr, tt.err)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("longestSubsequence() succeeded unexpectedly")

			}
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("longestSubsequence() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_ngrams(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		l    int
		want []string
	}{
		{s: "hello", l: 3, want: []string{"hel", "ell", "llo"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ngrams(tt.s, tt.l)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ngrams() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_bitMaskOverlap(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		sub  string
		want bool
	}{
		{name: "found", s: "hello world", sub: "hello", want: true},
		{name: "not found", s: "hello", sub: "nanu", want: false},
		{name: "nanu not found", s: "hello world", sub: "nanu", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bitMaskOverlap(tt.s, tt.sub)
			if got != tt.want {
				t.Errorf("bitMaskOverlap() = %v, want %v", got, tt.want)
			}
		})
	}
}
