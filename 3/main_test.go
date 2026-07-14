package main

import (
	"reflect"
	"testing"
)

func mapEqual(a, b StringIntMap) bool {
	return reflect.DeepEqual(a.items, b.items)
}

func TestStringIntMap_Add(t *testing.T) {
	type args struct {
		key   string
		value int
	}
	tests := []struct {
		name          string
		originItems   []*MapItem
		expectedItems []*MapItem
		args          args
	}{
		{
			name:        "Casual Add",
			originItems: []*MapItem{},
			expectedItems: []*MapItem{
				{key: "0", val: 0},
			},
			args: args{
				key:   "0",
				value: 0,
			},
		},
		{
			name:        "Add empty key",
			originItems: []*MapItem{},
			expectedItems: []*MapItem{
				{key: "", val: 1},
			},
			args: args{
				key:   "",
				value: 1,
			},
		},
		{
			name:        "Add space key",
			originItems: []*MapItem{},
			expectedItems: []*MapItem{
				{key: " ", val: 1},
			},
			args: args{
				key:   " ",
				value: 1,
			},
		},
		{
			name:        "Add negative value",
			originItems: []*MapItem{},
			expectedItems: []*MapItem{
				{key: "0", val: -1},
			},
			args: args{
				key:   "0",
				value: -1,
			},
		},
		{
			name:        "Add str key",
			originItems: []*MapItem{},
			expectedItems: []*MapItem{
				{key: "qwerty", val: 99},
			},
			args: args{
				key:   "qwerty",
				value: 99,
			},
		},
		{
			name: "Add existing key",
			originItems: []*MapItem{
				{key: "key", val: 0},
			},
			expectedItems: []*MapItem{
				{key: "key", val: 99},
			},
			args: args{
				key:   "key",
				value: 99,
			},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			m := StringIntMap{
				items: tCase.originItems,
			}
			m.Add(tCase.args.key, tCase.args.value)
			if !reflect.DeepEqual(m.items, tCase.expectedItems) {
				t.Errorf("Add() = %v, want %v", m.items, tCase.expectedItems)
			}
		})
	}
}

func TestStringIntMap_Copy(t *testing.T) {
	tests := []struct {
		name        string
		originItems []*MapItem
		expectedMap map[string]int
	}{
		{
			name: "Casual Copy",
			originItems: []*MapItem{
				{key: "key", val: 1},
				{key: "key1", val: 2},
				{key: "key2", val: 3},
				{key: "key3", val: 4},
			},
			expectedMap: map[string]int{
				"key":  1,
				"key1": 2,
				"key2": 3,
				"key3": 4,
			},
		},
		{
			name:        "Empty Copy",
			originItems: []*MapItem{},
			expectedMap: map[string]int{},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			m := StringIntMap{
				items: tCase.originItems,
			}
			mapCopy := m.Copy()
			if !reflect.DeepEqual(*mapCopy, tCase.expectedMap) {
				t.Errorf("Copy() = %v, want %v", mapCopy, tCase.expectedMap)
			}
		})
	}
}

func TestStringIntMap_CopyToMap(t *testing.T) {
	tests := []struct {
		name        string
		originMap   StringIntMap
		expectedMap StringIntMap
	}{
		{
			name: "Casual Copy",
			originMap: StringIntMap{
				items: []*MapItem{
					{key: "key", val: 1},
					{key: "key1", val: 2},
					{key: "key2", val: 3},
					{key: "key3", val: 4},
				},
			},
			expectedMap: StringIntMap{
				items: []*MapItem{
					{key: "key", val: 1},
					{key: "key1", val: 2},
					{key: "key2", val: 3},
					{key: "key3", val: 4},
				},
			},
		},
		{
			name: "Empty Copy",
			originMap: StringIntMap{
				items: []*MapItem{},
			},
			expectedMap: StringIntMap{
				items: []*MapItem{},
			},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			got := tCase.originMap.CopyToMap()
			if !mapEqual(*got, tCase.expectedMap) {
				t.Errorf("CopyToMap() = %v, want %v", got, tCase.expectedMap)
			}
			tCase.originMap.Add("key4", 5)
			if mapEqual(*got, tCase.originMap) {
				t.Errorf("CopyToMap():side effect")
			}
		})
	}
}

func TestStringIntMap_Exists(t *testing.T) {
	tests := []struct {
		name        string
		originItems []*MapItem
		key         string
		wantValue   int
		wantExists  bool
	}{
		{
			name: "Exists",
			originItems: []*MapItem{
				{key: "key", val: 1},
			},
			key:        "key",
			wantValue:  1,
			wantExists: true,
		},
		{
			name: "Exists empty key",
			originItems: []*MapItem{
				{key: "", val: 1},
			},
			key:        "",
			wantValue:  1,
			wantExists: true,
		},
		{
			name: "Not exists",
			originItems: []*MapItem{
				{key: "key", val: 1},
			},
			key:        "key1",
			wantValue:  *new(int),
			wantExists: false,
		},
		{
			name:        "Not exists from empty",
			originItems: []*MapItem{},
			key:         "key1",
			wantValue:   *new(int),
			wantExists:  false,
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			m := StringIntMap{
				items: tCase.originItems,
			}
			gotVal, gotExists := m.Exists(tCase.key)
			if gotVal != tCase.wantValue {
				t.Errorf("Exists() got value = %v, want %v", gotVal, tCase.wantValue)
			}
			if gotExists != tCase.wantExists {
				t.Errorf("Exists() got exists = %v, want %v", gotExists, tCase.wantExists)
			}
		})
	}
}

func TestStringIntMap_Remove(t *testing.T) {
	tests := []struct {
		name      string
		originMap StringIntMap
		key       string
		wantMap   StringIntMap
	}{
		{
			name: "Remove",
			originMap: StringIntMap{
				items: []*MapItem{
					{key: "key", val: 1},
				},
			},
			key: "key",
			wantMap: StringIntMap{
				items: []*MapItem{},
			},
		},
		{
			name: "Remove from empty",
			originMap: StringIntMap{
				items: []*MapItem{},
			},
			key: "key",
			wantMap: StringIntMap{
				items: []*MapItem{},
			},
		},
		{
			name: "Remove from not exists",
			originMap: StringIntMap{
				items: []*MapItem{
					{key: "key1", val: 1},
				},
			},
			key: "key",
			wantMap: StringIntMap{
				items: []*MapItem{
					{key: "key1", val: 1},
				},
			},
		},
	}
	for _, tCase := range tests {
		t.Run(tCase.name, func(t *testing.T) {
			tCase.originMap.Remove(tCase.key)
			if !mapEqual(tCase.originMap, tCase.wantMap) {
				t.Errorf("Remove() = %v, want %v", tCase.originMap, tCase.wantMap)
			}
		})
	}
}
