package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var errRepeatedMember = errors.New("httpx: repeated member in a JSON object")

// DecodeStrict decodes a write body strictly: no unknown field (the outer decoder's setting does not reach an
// UnmarshalJSON) and no repeated member, which encoding/json would resolve by keeping the last one. A request type calls
// it from its own UnmarshalJSON, decoding into a method-less copy of itself.
func DecodeStrict(data []byte, dst any) error {
	if err := rejectRepeatedMembers(json.NewDecoder(bytes.NewReader(data))); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// rejectRepeatedMembers walks one JSON value and fails when an object, at any depth, has the same key twice.
// Keys are compared once decoded and folded the way encoding/json matches a key to a field, so "name" and "Name" are
// the same key. The body was already validated as JSON by the outer decoder.
func rejectRepeatedMembers(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]struct{}{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return err
			}
			key, _ := keyTok.(string)
			key = foldMemberName(key)
			if _, dup := seen[key]; dup {
				return errRepeatedMember
			}
			seen[key] = struct{}{}
			if err := rejectRepeatedMembers(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	case json.Delim('['):
		for dec.More() {
			if err := rejectRepeatedMembers(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	}
	return nil
}

// foldMemberName folds a key the way encoding/json does when it matches a key to a struct field: ASCII letters to
// upper case, and any other rune to the smallest rune of its unicode.SimpleFold orbit.
func foldMemberName(key string) string {
	var b strings.Builder
	b.Grow(len(key))
	for _, r := range key {
		if r < utf8.RuneSelf {
			if 'a' <= r && r <= 'z' {
				r -= 'a' - 'A'
			}
			b.WriteRune(r)
			continue
		}
		for {
			next := unicode.SimpleFold(r)
			if next <= r {
				r = next
				break
			}
			r = next
		}
		b.WriteRune(r)
	}
	return b.String()
}
