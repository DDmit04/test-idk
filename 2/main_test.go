package main

import (
	"reflect"
	"testing"
)

func Test_addElements(t *testing.T) {
	type args struct {
		arr     []int
		newElem int
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{
			name: "regular case",
			args: args{
				arr:     []int{1, 2, 3, 4, 5},
				newElem: 5,
			},
			want: []int{1, 2, 3, 4, 5, 5},
		},
		{
			name: "empty array",
			args: args{
				arr:     []int{},
				newElem: 5,
			},
			want: []int{5},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {

			got := addElements(tCase.args.arr, tCase.args.newElem)

			if !reflect.DeepEqual(got, tCase.want) {
				t.Errorf("addElements() = %v, want %v", got, tCase.want)
			}
			if reflect.DeepEqual(got, tCase.args.arr) {
				t.Errorf("addElements():side effect")
			}
		})
	}
}

func Test_copySlice(t *testing.T) {
	type args struct {
		arr []int
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{
			name: "copy slice",
			args: args{
				arr: []int{1, 2, 3, 4, 5},
			},
			want: []int{1, 2, 3, 4, 5},
		},
		{
			name: "copy empty slice",
			args: args{
				arr: []int{},
			},
			want: []int{},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {

			got := copySlice(tCase.args.arr)
			if !reflect.DeepEqual(got, tCase.want) {
				t.Errorf("copySlice() = %v, want %v", got, tCase.want)
			}

			got = append(got, 0)
			if reflect.DeepEqual(got, tCase.args.arr) {
				t.Errorf("copySlice():side effect")
			}
		})
	}
}

func Test_genArr(t *testing.T) {
	type args struct {
		arrLen int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "regular case 2",
			args: args{
				arrLen: 2,
			},
			want: 2,
		},
		{
			name: "regular case 100",
			args: args{
				arrLen: 100,
			},
			want: 100,
		},
		{
			name: "case 0",
			args: args{
				arrLen: 0,
			},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := len(genArr(tt.args.arrLen))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("genArr() len = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_removeElement(t *testing.T) {
	type args struct {
		arr   []int
		index int
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{
			name: "remove first element",
			args: args{
				arr:   []int{1, 2, 3, 4, 5},
				index: 0,
			},
			want: []int{2, 3, 4, 5},
		},
		{
			name: "remove from empty",
			args: args{
				arr:   []int{},
				index: 0,
			},
			want: []int{},
		},
		{
			name: "remove last element",
			args: args{
				arr:   []int{1, 2, 3, 4, 5},
				index: 4,
			},
			want: []int{1, 2, 3, 4},
		},
		{
			name: "remove mid element",
			args: args{
				arr:   []int{1, 2, 3, 4, 5},
				index: 2,
			},
			want: []int{1, 2, 4, 5},
		},
		{
			name: "remove element negative",
			args: args{
				arr:   []int{1, 2, 3, 4, 5},
				index: -8,
			},
			want: []int{1, 2, 4, 5},
		},
		{
			name: "remove element negative out of bounds",
			args: args{
				arr:   []int{1, 2, 3, 4, 5},
				index: -12,
			},
			want: []int{1, 2, 3, 5},
		},
	}
	for _, tCase := range tests {

		t.Run(tCase.name, func(t *testing.T) {
			got := removeElement(tCase.args.arr, tCase.args.index)
			if !reflect.DeepEqual(got, tCase.want) {
				t.Errorf("removeElement() = %v, want %v", got, tCase.want)
			}

			got = append(got, 0)
			got = append(got, 0)
			if len(got) == len(tCase.args.arr) {
				t.Errorf("removeElement():side effect")
			}
		})
	}
}

func Test_sliceExample(t *testing.T) {
	type args struct {
		arr []int
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{
			name: "slice example",
			args: args{
				arr: []int{1, 2, 3, 4, 5},
			},
			want: []int{2, 4},
		},
		{
			name: "slice example with zero",
			args: args{
				arr: []int{0, 1, 2, 3, 4, 5},
			},
			want: []int{0, 2, 4},
		},
		{
			name: "slice example with negative",
			args: args{
				arr: []int{-1, -2, -3, 1, 2, 3},
			},
			want: []int{-2, 2},
		},
		{
			name: "slice example empty",
			args: args{
				arr: []int{},
			},
			want: []int{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sliceExample(tt.args.arr)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("sliceExample() = %v, want %v", got, tt.want)
			}
		})
	}
}
