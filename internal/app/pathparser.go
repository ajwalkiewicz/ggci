package app

import (
	"fmt"
	"strings"
)

func ParsePathFlag(flag string) ([]string, error) {
	if len(flag) == 0 {
		return nil, fmt.Errorf("empty flag value")
	}

	var result []string
	var path strings.Builder
	insideSingleQuotes := false
	insideDoubleQuotes := false

	appendPath := func() error {
		if path.Len() == 0 {
			return fmt.Errorf("path cannot be empty (most likely due to wrongly written file with comma)")
		}

		result = append(result, path.String())
		path.Reset()
		return nil
	}

	for _, ch := range flag {
		switch ch {
		case '\'':
			if insideDoubleQuotes {
				path.WriteRune(ch)
			} else {
				insideSingleQuotes = !insideSingleQuotes
			}
		case '"':
			if insideSingleQuotes {
				path.WriteRune(ch)
			} else {
				insideDoubleQuotes = !insideDoubleQuotes
			}
		case ',':
			if insideSingleQuotes || insideDoubleQuotes {
				path.WriteRune(ch)
			} else if err := appendPath(); err != nil {
				return nil, err
			}
		default:
			path.WriteRune(ch)
		}
	}

	if insideSingleQuotes || insideDoubleQuotes {
		return nil, fmt.Errorf("unterminated quote in path")
	}

	if err := appendPath(); err != nil {
		return nil, err
	}

	return result, nil
}
