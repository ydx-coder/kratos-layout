package utils

import (
	"sort"
	"strings"
)

func SortStringAndRemoveAllSpaces(s string) string {
	cleanedString := strings.ReplaceAll(s, " ", "")
	sliceString := strings.Split(cleanedString, ",")
	sort.Strings(sliceString)
	return strings.Join(sliceString, ",")
}
