package advanced

import (
	"errors"
	"reflect"
	"testing"
)

func Test_longestSubsequence(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		a       string
		b       string
		want    string
		wantErr bool
		err     error
	}{
		// TODO: Add test cases.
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
		// TODO: Add test cases.
		{s: "hello", l: 3, want: []string{"hel", "ell", "llo"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ngrams(tt.s, tt.l)
			// TODO: update the condition below to compare got with tt.want.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ngrams() = %v, want %v", got, tt.want)
			}
		})
	}
}
