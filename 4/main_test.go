package main

import (
	"slices"
	"testing"
)

func Test_substructSlices(t *testing.T) {
	type args struct {
		base []string
		sub  []string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{
			name: "Common substruct",
			args: args{
				base: []string{"1", "2", "3", "4", "5", "6"},
				sub:  []string{"1", "4", "6"},
			},
			want: []string{"2", "3", "5"},
		},
		{
			name: "Common substruct diff order",
			args: args{
				base: []string{"2", "1", "3", "6", "5", "4"},
				sub:  []string{"1", "2", "6"},
			},
			want: []string{"3", "5", "4"},
		},
		{
			name: "Empty base substruct",
			args: args{
				base: []string{},
				sub:  []string{"1", "4", "6"},
			},
			want: []string{},
		},
		{
			name: "Empty sub substruct",
			args: args{
				base: []string{"1", "2", "3", "4", "5", "6"},
				sub:  []string{},
			},
			want: []string{"1", "2", "3", "4", "5", "6"},
		},
		{
			name: "Empty all substruct",
			args: args{
				base: []string{},
				sub:  []string{},
			},
			want: []string{},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			got := substructSlices(tCase.args.base, tCase.args.sub)
			if !slices.Equal(got, tCase.want) {
				t.Errorf("substructSlices() = %v, want %v", got, tCase.want)
			}
		})
	}
}
