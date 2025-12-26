package utils

import (
	"math/rand"
	"strings"
	"time"
)

var rng *rand.Rand

func init() {
	rng = rand.New(rand.NewSource(time.Now().UnixNano()))
}

func RandomSlug() string {
	lowerLetters := "abcdefghijklmnopqrstuvwxyz"
	upperLetters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits := "0123456789"

	arr := lowerLetters + upperLetters + digits
	arrLength := len(arr)

	slug := strings.Builder{}

	for range 6 {
		idx := rng.Intn(arrLength)
		choice := arr[idx]
		slug.WriteByte(choice)
	}

	return slug.String()
}
