package timeutil

import (
	"fmt"
	"strings"
	"time"
)

// Layouts aceitos pela API. O frontend envia aaaa-mm-dd nos formulários,
// mas filtros antigos usam dd-mm-aaaa.
var dateLayouts = []string{"2006-01-02", "02-01-2006", "02/01/2006"}

// ParseDate converte uma data textual para time.Time.
func ParseDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)

	for _, layout := range dateLayouts {
		if date, err := time.Parse(layout, value); err == nil {
			return date, nil
		}
	}

	return time.Time{}, fmt.Errorf("data inválida %q, use o formato aaaa-mm-dd", value)
}

// ParseOptionalDate devolve nil quando o valor está vazio.
func ParseOptionalDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	date, err := ParseDate(value)
	if err != nil {
		return nil, err
	}

	return &date, nil
}

// EndOfDay devolve o fim do dia para usarmos comparações exclusivas (< próximo dia).
func EndOfDay(date time.Time) time.Time {
	return date.AddDate(0, 0, 1)
}
