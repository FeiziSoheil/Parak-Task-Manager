package location

import (
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
)

// CaseInsensitiveExact returns a MongoDB filter for an exact case-insensitive match.
func CaseInsensitiveExact(field, value string) bson.E {
	v := strings.TrimSpace(value)
	if v == "" {
		return bson.E{}
	}
	return bson.E{Key: field, Value: bson.M{
		"$regex":   "^" + regexp.QuoteMeta(v) + "$",
		"$options": "i",
	}}
}

// MergeMatch adds case-insensitive exact filters for non-empty province and city values.
func MergeMatch(match bson.M, province, city string) {
	if e := CaseInsensitiveExact("province", province); e.Key != "" {
		match[e.Key] = e.Value
	}
	if e := CaseInsensitiveExact("city", city); e.Key != "" {
		match[e.Key] = e.Value
	}
}
