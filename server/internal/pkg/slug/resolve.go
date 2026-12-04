package slug

import (
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var allowedSlug = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var ErrInvalid = errors.New("Slug 仅允许英文字母、数字、连字符（-）和下划线（_）")

// Resolve preserves a valid custom slug, or generates a random v4 UUID for a blank value.
func Resolve(value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		id, err := uuid.NewRandom()
		if err != nil {
			return "", err
		}
		return id.String(), nil
	}
	if !allowedSlug.MatchString(value) {
		return "", ErrInvalid
	}
	return value, nil
}
