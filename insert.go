package nql

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

type insertData struct {
	PlaceholderFormat PlaceholderFormat
	Prefixes          []Sqlizer
	StatementKeyword  string
	Options           []string
	Into              string
	Columns           []string
	Values            [][]any
	Suffixes          []Sqlizer
	Select            *SelectBuilder
}

// InsertBuilder builds mutable SQL INSERT statements.
type InsertBuilder struct {
	data insertData
}

// Insert returns a new mutable InsertBuilder.
func Insert(into string) *InsertBuilder {
	return (&InsertBuilder{
		data: insertData{
			PlaceholderFormat: DefaultPlaceholderFormat(),
		},
	}).Into(into)
}

// Clone returns a copy of b with independent top-level slice storage.
func (b *InsertBuilder) Clone() *InsertBuilder {
	if b == nil {
		return nil
	}

	clone := *b
	clone.data = b.data
	clone.data.Prefixes = append([]Sqlizer(nil), b.data.Prefixes...)
	clone.data.Options = append([]string(nil), b.data.Options...)
	clone.data.Columns = append([]string(nil), b.data.Columns...)
	clone.data.Suffixes = append([]Sqlizer(nil), b.data.Suffixes...)

	if b.data.Values != nil {
		clone.data.Values = make([][]any, len(b.data.Values))
		for i, row := range b.data.Values {
			clone.data.Values[i] = append([]any(nil), row...)
		}
	}

	return &clone
}

// Replace returns a new InsertBuilder with REPLACE keyword.
func Replace(into string) *InsertBuilder {
	return Insert(into).statementKeyword("REPLACE")
}

// PlaceholderFormat sets the query placeholder format.
func (b *InsertBuilder) PlaceholderFormat(f PlaceholderFormat) *InsertBuilder {
	b.data.PlaceholderFormat = normalizePlaceholderFormat(f)
	return b
}

// Prefix adds an expression to the beginning of the query.
func (b *InsertBuilder) Prefix(sql string, args ...any) *InsertBuilder {
	return b.PrefixExpr(Expr(sql, args...))
}

// PrefixExpr adds an expression to the beginning of the query.
func (b *InsertBuilder) PrefixExpr(expr Sqlizer) *InsertBuilder {
	b.data.Prefixes = append(b.data.Prefixes, expr)
	return b
}

// Options adds keyword options before INTO.
func (b *InsertBuilder) Options(options ...string) *InsertBuilder {
	b.data.Options = append(b.data.Options, options...)
	return b
}

// Into sets the destination table.
func (b *InsertBuilder) Into(into string) *InsertBuilder {
	b.data.Into = into
	return b
}

// Columns adds insert columns.
func (b *InsertBuilder) Columns(columns ...string) *InsertBuilder {
	b.data.Columns = append(b.data.Columns, columns...)
	return b
}

// Values appends one VALUES row.
func (b *InsertBuilder) Values(values ...any) *InsertBuilder {
	b.data.Values = append(b.data.Values, values)
	return b
}

// Suffix adds an expression to the end of the query.
func (b *InsertBuilder) Suffix(sql string, args ...any) *InsertBuilder {
	return b.SuffixExpr(Expr(sql, args...))
}

// SuffixExpr adds an expression to the end of the query.
func (b *InsertBuilder) SuffixExpr(expr Sqlizer) *InsertBuilder {
	b.data.Suffixes = append(b.data.Suffixes, expr)
	return b
}

// SetMap resets columns and values from a map in stable key order.
func (b *InsertBuilder) SetMap(clauses map[string]any) *InsertBuilder {
	cols := make([]string, 0, len(clauses))
	for col := range clauses {
		cols = append(cols, col)
	}
	sort.Strings(cols)

	vals := make([]any, 0, len(cols))
	for _, col := range cols {
		vals = append(vals, clauses[col])
	}

	b.data.Columns = cols
	b.data.Values = [][]any{vals}
	return b
}

// Select sets the SELECT clause for insert query.
// If both Values and Select are used, Select has priority.
func (b *InsertBuilder) Select(sb *SelectBuilder) *InsertBuilder {
	b.data.Select = sb
	return b
}

// ToSql builds the query into SQL and bound args.
func (b *InsertBuilder) ToSql() (string, []any, error) {
	if b.data.Into == "" {
		return "", nil, errors.New("insert statements must specify a table")
	}
	if len(b.data.Values) == 0 && b.data.Select == nil {
		return "", nil, errors.New("insert statements must have at least one set of values or select clause")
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

	if b.data.StatementKeyword == "" {
		sql.WriteString("INSERT ")
	} else {
		sql.WriteString(b.data.StatementKeyword)
		sql.WriteString(" ")
	}

	if len(b.data.Options) > 0 {
		sql.WriteString(strings.Join(b.data.Options, " "))
		sql.WriteString(" ")
	}

	sql.WriteString("INTO ")
	sql.WriteString(b.data.Into)
	sql.WriteString(" ")

	if len(b.data.Columns) > 0 {
		sql.WriteString("(")
		sql.WriteString(strings.Join(b.data.Columns, ","))
		sql.WriteString(") ")
	}

	if b.data.Select != nil {
		args, err = b.appendSelectToSQL(sql, args)
	} else {
		args, err = b.appendValuesToSQL(sql, args)
	}
	if err != nil {
		return "", nil, err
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
func (b *InsertBuilder) MustSql() (string, []any) {
	sql, args, err := b.ToSql()
	if err != nil {
		panic(err)
	}
	return sql, args
}

func (b *InsertBuilder) appendValuesToSQL(w io.Writer, args []any) ([]any, error) {
	if len(b.data.Values) == 0 {
		return args, errors.New("values for insert statements are not set")
	}

	if _, err := io.WriteString(w, "VALUES "); err != nil {
		return nil, err
	}

	valuesStrings := make([]string, len(b.data.Values))
	for r, row := range b.data.Values {
		valueStrings := make([]string, len(row))
		for v, val := range row {
			if vs, ok := val.(Sqlizer); ok {
				vsql, vargs, err := nestedToSql(vs)
				if err != nil {
					return nil, err
				}
				valueStrings[v] = vsql
				args = append(args, vargs...)
			} else {
				valueStrings[v] = "?"
				args = append(args, val)
			}
		}
		valuesStrings[r] = fmt.Sprintf("(%s)", strings.Join(valueStrings, ","))
	}

	if _, err := io.WriteString(w, strings.Join(valuesStrings, ",")); err != nil {
		return nil, err
	}

	return args, nil
}

func (b *InsertBuilder) appendSelectToSQL(w io.Writer, args []any) ([]any, error) {
	if b.data.Select == nil {
		return args, errors.New("select clause for insert statements are not set")
	}

	selectSQL, selectArgs, err := nestedToSql(b.data.Select)
	if err != nil {
		return args, err
	}

	if _, err := io.WriteString(w, selectSQL); err != nil {
		return nil, err
	}

	return append(args, selectArgs...), nil
}

func (b *InsertBuilder) statementKeyword(keyword string) *InsertBuilder {
	b.data.StatementKeyword = keyword
	return b
}
