package nql

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type updateData struct {
	PlaceholderFormat PlaceholderFormat
	Prefixes          []Sqlizer
	Table             string
	SetClauses        []setClause
	From              Sqlizer
	WhereParts        []Sqlizer
	OrderBys          []string
	Limit             string
	Offset            string
	Suffixes          []Sqlizer
}

type setClause struct {
	column string
	value  any
}

// UpdateBuilder builds mutable SQL UPDATE statements.
type UpdateBuilder struct {
	data updateData
}

// Update returns a new mutable UpdateBuilder.
func Update(table string) *UpdateBuilder {
	return (&UpdateBuilder{
		data: updateData{
			PlaceholderFormat: DefaultPlaceholderFormat(),
		},
	}).Table(table)
}

// Clone returns a copy of b with independent top-level slice storage.
func (b *UpdateBuilder) Clone() *UpdateBuilder {
	if b == nil {
		return nil
	}

	clone := *b
	clone.data = b.data
	clone.data.Prefixes = append([]Sqlizer(nil), b.data.Prefixes...)
	clone.data.SetClauses = append([]setClause(nil), b.data.SetClauses...)
	clone.data.WhereParts = append([]Sqlizer(nil), b.data.WhereParts...)
	clone.data.OrderBys = append([]string(nil), b.data.OrderBys...)
	clone.data.Suffixes = append([]Sqlizer(nil), b.data.Suffixes...)
	return &clone
}

// PlaceholderFormat sets the query placeholder format.
func (b *UpdateBuilder) PlaceholderFormat(f PlaceholderFormat) *UpdateBuilder {
	b.data.PlaceholderFormat = normalizePlaceholderFormat(f)
	return b
}

// Prefix adds an expression to the beginning of the query.
func (b *UpdateBuilder) Prefix(sql string, args ...any) *UpdateBuilder {
	return b.PrefixExpr(Expr(sql, args...))
}

// PrefixExpr adds an expression to the beginning of the query.
func (b *UpdateBuilder) PrefixExpr(expr Sqlizer) *UpdateBuilder {
	b.data.Prefixes = append(b.data.Prefixes, expr)
	return b
}

// Table sets the table to update.
func (b *UpdateBuilder) Table(table string) *UpdateBuilder {
	b.data.Table = table
	return b
}

// Set adds a SET clause.
func (b *UpdateBuilder) Set(column string, value any) *UpdateBuilder {
	b.data.SetClauses = append(b.data.SetClauses, setClause{column: column, value: value})
	return b
}

// SetMap adds SET clauses from a map in stable key order.
func (b *UpdateBuilder) SetMap(clauses map[string]any) *UpdateBuilder {
	keys := make([]string, 0, len(clauses))
	for key := range clauses {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		b.Set(key, clauses[key])
	}
	return b
}

// From adds a FROM clause.
func (b *UpdateBuilder) From(from string) *UpdateBuilder {
	b.data.From = newPart(from)
	return b
}

// FromSelect adds a subquery into the FROM clause.
func (b *UpdateBuilder) FromSelect(from *SelectBuilder, alias string) *UpdateBuilder {
	from.PlaceholderFormat(Question)
	b.data.From = Alias(from, alias)
	return b
}

// Where adds WHERE expressions.
func (b *UpdateBuilder) Where(pred any, args ...any) *UpdateBuilder {
	b.data.WhereParts = append(b.data.WhereParts, newWherePart(pred, args...))
	return b
}

// OrderBy adds ORDER BY expressions.
func (b *UpdateBuilder) OrderBy(orderBys ...string) *UpdateBuilder {
	b.data.OrderBys = append(b.data.OrderBys, orderBys...)
	return b
}

// Limit sets LIMIT.
func (b *UpdateBuilder) Limit(limit uint64) *UpdateBuilder {
	b.data.Limit = strconv.FormatUint(limit, 10)
	return b
}

// Offset sets OFFSET.
func (b *UpdateBuilder) Offset(offset uint64) *UpdateBuilder {
	b.data.Offset = strconv.FormatUint(offset, 10)
	return b
}

// Suffix adds an expression to the end of the query.
func (b *UpdateBuilder) Suffix(sql string, args ...any) *UpdateBuilder {
	return b.SuffixExpr(Expr(sql, args...))
}

// SuffixExpr adds an expression to the end of the query.
func (b *UpdateBuilder) SuffixExpr(expr Sqlizer) *UpdateBuilder {
	b.data.Suffixes = append(b.data.Suffixes, expr)
	return b
}

// ToSql builds the query into SQL and bound args.
func (b *UpdateBuilder) ToSql() (string, []any, error) {
	if b.data.Table == "" {
		return "", nil, errors.New("update statements must specify a table")
	}
	if len(b.data.SetClauses) == 0 {
		return "", nil, errors.New("update statements must have at least one Set clause")
	}

	sql := &bytes.Buffer{}
	var args []any
	var err error

	if len(b.data.Prefixes) > 0 {
		args, err = appendToSql(b.data.Prefixes, sql, " ", args)
		if err != nil {
			return "", nil, err
		}
		sql.WriteString(" ")
	}

	sql.WriteString("UPDATE ")
	sql.WriteString(b.data.Table)
	sql.WriteString(" SET ")

	setSQLs := make([]string, len(b.data.SetClauses))
	for i, clause := range b.data.SetClauses {
		var valSQL string
		if vs, ok := clause.value.(Sqlizer); ok {
			var vsql string
			var vargs []any
			vsql, vargs, err = nestedToSql(vs)
			if err != nil {
				return "", nil, err
			}
			if _, ok := clause.value.(*SelectBuilder); ok {
				valSQL = fmt.Sprintf("(%s)", vsql)
			} else {
				valSQL = vsql
			}
			args = append(args, vargs...)
		} else {
			valSQL = "?"
			args = append(args, clause.value)
		}
		setSQLs[i] = fmt.Sprintf("%s = %s", clause.column, valSQL)
	}
	sql.WriteString(strings.Join(setSQLs, ", "))

	if b.data.From != nil {
		sql.WriteString(" FROM ")
		args, err = appendToSql([]Sqlizer{b.data.From}, sql, "", args)
		if err != nil {
			return "", nil, err
		}
	}

	if len(b.data.WhereParts) > 0 {
		sql.WriteString(" WHERE ")
		args, err = appendToSql(b.data.WhereParts, sql, " AND ", args)
		if err != nil {
			return "", nil, err
		}
	}

	if len(b.data.OrderBys) > 0 {
		sql.WriteString(" ORDER BY ")
		sql.WriteString(strings.Join(b.data.OrderBys, ", "))
	}

	if b.data.Limit != "" {
		sql.WriteString(" LIMIT ")
		sql.WriteString(b.data.Limit)
	}

	if b.data.Offset != "" {
		sql.WriteString(" OFFSET ")
		sql.WriteString(b.data.Offset)
	}

	if len(b.data.Suffixes) > 0 {
		sql.WriteString(" ")
		args, err = appendToSql(b.data.Suffixes, sql, " ", args)
		if err != nil {
			return "", nil, err
		}
	}

	out, err := b.data.PlaceholderFormat.ReplacePlaceholders(sql.String())
	return out, args, err
}

// MustSql builds SQL or panics on error.
func (b *UpdateBuilder) MustSql() (string, []any) {
	sql, args, err := b.ToSql()
	if err != nil {
		panic(err)
	}
	return sql, args
}
