package queryfilter

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type Operator string

const (
	GreaterEqual Operator = "gte"
	LessThan     Operator = "lt"
	LessEqual    Operator = "lte"
)

type Filter struct {
	Field    string
	Operator Operator
	Value    string
}

type FieldType int

const (
	StringType FieldType = iota
	IntType
	DateType
)

type FieldSpec struct {
	Column string
	Type   FieldType
}

type FieldMap map[string]FieldSpec

// Apply monta dinamicamente as condições WHERE.
func Apply(
	db *gorm.DB,
	filters []Filter,
	fields FieldMap,
) (*gorm.DB, error) {

	for _, filter := range filters {

		// Verifica se o campo está permitido.
		spec, exists := fields[filter.Field]
		if !exists {
			return nil,
				apperror.BadRequest(
					fmt.Sprintf("Campo não permitido: %s", filter.Field),
					nil,
				)
		}

		// Converte o valor para o tipo esperado.
		value, err := parseValue(filter.Value, spec.Type)
		if err != nil {
			return nil, fmt.Errorf(
				"valor inválido para %s: %w",
				filter.Field,
				err,
			)
		}

		// Aplica o operador correspondente.
		switch filter.Operator {

		case GreaterEqual:
			db = db.Where(spec.Column+" >= ?", value)

		case LessThan:
			db = db.Where(spec.Column+" < ?", value)

		case LessEqual:
			db = db.Where(spec.Column+" <= ?", value)

		default:
			return nil, fmt.Errorf(
				"operador não permitido: %s",
				filter.Operator,
			)
		}
	}

	return db, nil
}

// Converte os valores recebidos para os tipos adequados.
func parseValue(value string, fieldType FieldType) (any, error) {

	switch fieldType {

	case StringType:
		return value, nil

	case IntType:
		return strconv.ParseInt(value, 10, 64)

	case DateType:
		return parseDate(value)

	default:
		return nil, fmt.Errorf("tipo não suportado")
	}
}

// Layouts aceitos na entrada. O formato esperado pelo frontend é dd-mm-aaaa,
// mas também aceitamos dd/mm/aaaa e o ISO aaaa-mm-dd.
var dateLayouts = []string{"02-01-2006", "02/01/2006", "2006-01-02"}

// parseDate converte a data recebida para o formato aceito pelo SQL (aaaa-mm-dd).
func parseDate(value string) (string, error) {
	value = strings.TrimSpace(value)

	for _, layout := range dateLayouts {
		if date, err := time.Parse(layout, value); err == nil {
			return date.Format("2006-01-02"), nil
		}
	}

	return "", fmt.Errorf("data inválida %q, use o formato dd-mm-aaaa", value)
}
