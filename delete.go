package nql

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
)

type deleteData struct {
	PlaceholderFormat PlaceholderFormat
	Prefixes          []Sqlizer
	From              string
	WhereParts        []Sqlizer
	OrderBys          []string
	Limit             string
	Offset            string
	Suffixes          []Sqlizer
}

// DeleteBuilder builds mutable SQL DELETE statements.
type DeleteBuilder struct {
	data deleteData
}

// Delete returns a new mutable DeleteBuilder.
func Delete(from string) *DeleteBuilder {
	return (&DeleteBuilder{
		data: deleteData{
			PlaceholderFormat: DefaultPlaceholderFormat(),
		},
	}).From(from)
}

// Clone returns a copy of b with independent top-level slice storage.
func (b *DeleteBuilder) Clone() *DeleteBuilder {
	if b == nil {
		return nil
	}

	clone := *b
	clone.data = b.data
	clone.data.Prefixes = append([]Sqlizer(nil), b.data.Prefixes...)
	clone.data.WhereParts = append([]Sqlizer(nil), b.data.WhereParts...)
	clone.data.OrderBys = append([]string(nil), b.data.OrderBys...)
	clone.data.Suffixes = append([]Sqlizer(nil), b.data.Suffixes...)
	return &clone
}

// PlaceholderFormat sets the query placeholder format.
func (b *DeleteBuilder) PlaceholderFormat(f PlaceholderFormat) *DeleteBuilder {
	b.data.PlaceholderFormat = normalizePlaceholderFormat(f)
	return b
}

// Prefix adds an expression to the beginning of the query.
func (b *DeleteBuilder) Prefix(sql string, args ...any) *DeleteBuilder {
	return b.PrefixExpr(Expr(sql, args...))
}

// PrefixExpr adds an expression to the beginning of the query.
func (b *DeleteBuilder) PrefixExpr(expr Sqlizer) *DeleteBuilder {
	b.data.Prefixes = append(b.data.Prefixes, expr)
	return b
}

// From sets the table to delete from.
func (b *DeleteBuilder) From(from string) *DeleteBuilder {
	b.data.From = from
	return b
}

// Where adds WHERE expressions.
func (b *DeleteBuilder) Where(pred any, args ...any) *DeleteBuilder {
	b.data.WhereParts = append(b.data.WhereParts, newWherePart(pred, args...))
	return b
}

// OrderBy adds ORDER BY expressions.
func (b *DeleteBuilder) OrderBy(orderBys ...string) *DeleteBuilder {
	b.data.OrderBys = append(b.data.OrderBys, orderBys...)
	return b
}

// Limit sets LIMIT.
func (b *DeleteBuilder) Limit(limit uint64) *DeleteBuilder {
	b.data.Limit = strconv.FormatUint(limit, 10)
	return b
}

// Offset sets OFFSET.
func (b *DeleteBuilder) Offset(offset uint64) *DeleteBuilder {
	b.data.Offset = strconv.FormatUint(offset, 10)
	return b
}

// Suffix adds an expression to the end of the query.
func (b *DeleteBuilder) Suffix(sql string, args ...any) *DeleteBuilder {
	return b.SuffixExpr(Expr(sql, args...))
}

// SuffixExpr adds an expression to the end of the query.
func (b *DeleteBuilder) SuffixExpr(expr Sqlizer) *DeleteBuilder {
	b.data.Suffixes = append(b.data.Suffixes, expr)
	return b
}

// ToSql builds the query into SQL and bound args.
func (b *DeleteBuilder) ToSql() (string, []any, error) {
	if b.data.From == "" {
		return "", nil, errors.New("delete statements must specify a From table")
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

	sql.WriteString("DELETE FROM ")
	sql.WriteString(b.data.From)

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
func (b *DeleteBuilder) MustSql() (string, []any) {
	sql, args, err := b.ToSql()
	if err != nil {
		panic(err)
	}
	return sql, args
}
