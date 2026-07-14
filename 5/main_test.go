package main

import (
	"slices"
	"testing"
)

func Test_substructSlices(t *testing.T) {
	type args struct {
		base []int
		sub  []int
	}
	tests := []struct {
		name       string
		args       args
		wantSlice  []int
		wantExists bool
	}{
		{
			name: "Common substruct",
			args: args{
				base: []int{1, 2, 3, 4, 5, 6},
				sub:  []int{1, 4, 6},
			},
			wantSlice:  []int{2, 3, 5},
			wantExists: true,
		},
		{
			name: "Common substruct negative",
			args: args{
				base: []int{-4, -3, -2, -1, 1, 2, 3, 4, 5, 6},
				sub:  []int{-4, -1, 1, 4, 6},
			},
			wantSlice:  []int{-3, -2, 2, 3, 5},
			wantExists: true,
		},
		{
			name: "Common substruct diff order",
			args: args{
				base: []int{1, 5, 2, 6, 3},
				sub:  []int{1, 4, 6},
			},
			wantSlice:  []int{5, 2, 3},
			wantExists: true,
		},
		{
			name: "Empty base substruct",
			args: args{
				base: []int{},
				sub:  []int{1, 4, 6},
			},
			wantSlice:  []int{},
			wantExists: false,
		},
		{
			name: "Empty sub substruct",
			args: args{
				base: []int{1, 2, 3, 4, 5, 6},
				sub:  []int{},
			},
			wantSlice:  []int{1, 2, 3, 4, 5, 6},
			wantExists: true,
		},
		{
			name: "Empty all substruct",
			args: args{
				base: []int{},
				sub:  []int{},
			},
			wantSlice:  []int{},
			wantExists: false,
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			got, exists := substructSlices(tCase.args.base, tCase.args.sub)
			if !slices.Equal(got, tCase.wantSlice) {
				t.Errorf("substructSlices():slice = %v, want %v", got, tCase.wantSlice)
			}
			if exists != tCase.wantExists {
				t.Errorf("substructSlices():exists = %v, want %v", exists, tCase.wantExists)

			}
		})
	}
}
