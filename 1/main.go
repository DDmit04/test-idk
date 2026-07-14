package main

import (
	"encoding/hex"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

func main() {
	num8 := 0o11
	num16 := 0xff
	num := 125
	numFloat := 0.325
	str := "string"
	boolVar := true
	complexVar := 2 + 3i

	varMap := map[any]any{
		"num8Var":     num8,
		"num16Var":    num16,
		"numVar":      num,
		"numFloatVar": numFloat,
		"strVar":      str,
		"boolVar":     boolVar,
		"complexVar":  complexVar,
	}

	var fullStr strings.Builder
	for k, v := range varMap {
		vType := reflect.TypeOf(v)
		fmt.Println(fmt.Sprintf("\"%s\" is \"%s\" with value: \"%v\"", k, vType, v))
		fullStr.WriteString(fmt.Sprintf("%v", v))
	}
	fmt.Println(fmt.Sprintf("whole string: \"%s\"", fullStr.String()))
	runes := []rune(fullStr.String())
	fmt.Println(fmt.Sprintf("whole string runes: \"%c\"", runes))

	salt := "go-2024"
	saltHash := slices.Concat(runes[:len(runes)/2], []rune(salt), runes[len(runes)/2:])
	saltHashStr := hex.EncodeToString([]byte(string(saltHash[:])))
	fmt.Println(fmt.Sprintf("salt runes hash: \"%v\"", saltHashStr))

}
