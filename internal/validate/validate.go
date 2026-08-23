package validate

import (
    "fmt"
    "strings"
)

func NonEmpty(field, v string) error {
    if strings.TrimSpace(v) == "" {
        return fmt.Errorf("%s required", field)
    }
    return nil
}

func Positive(field string, n int) error {
    if n <= 0 {
        return fmt.Errorf("%s must be positive", field)
    }
    return nil
}
