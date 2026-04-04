package nql

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
)

type selectData struct {
	PlaceholderFormat PlaceholderFormat
	Prefixes          []Sqlizer
	Options           []string
	Columns           []Sqlizer
	From              Sqlizer
	Joins             []Sqlizer
	WhereParts        []Sqlizer
	GroupBys          []string
	HavingParts       []Sqlizer
	OrderByParts      []Sqlizer
	Limit             string
	Offset            string
	Suffixes          []Sqlizer
}

// SelectBuilder builds mutable SQL SELECT statements.
type SelectBuilder struct {
	data selectData
}

// Select returns a new mutable SelectBuilder.
func Select(columns ...string) *SelectBuilder {
	b := &SelectBuilder{
		data: selectData{
			PlaceholderFormat: DefaultPlaceholderFormat(),
		},
	}
	return b.Columns(columns...)
}

// Clone returns a copy of b with independent top-level slice storage.
func (b *SelectBuilder) Clone() *SelectBuilder {
	if b == nil {
		return nil
	}

	clone := *b
	clone.data = b.data
	clone.data.Prefixes = append([]Sqlizer(nil), b.data.Prefixes...)
	clone.data.Options = append([]string(nil), b.data.Options...)
	clone.data.Columns = append([]Sqlizer(nil), b.data.Columns...)
	clone.data.Joins = append([]Sqlizer(nil), b.data.Joins...)
	clone.data.WhereParts = append([]Sqlizer(nil), b.data.WhereParts...)
	clone.data.GroupBys = append([]string(nil), b.data.GroupBys...)
	clone.data.HavingParts = append([]Sqlizer(nil), b.data.HavingParts...)
	clone.data.OrderByParts = append([]Sqlizer(nil), b.data.OrderByParts...)
	clone.data.Suffixes = append([]Sqlizer(nil), b.data.Suffixes...)
	return &clone
}

// PlaceholderFormat sets the query placeholder format.
func (b *SelectBuilder) PlaceholderFormat(f PlaceholderFormat) *SelectBuilder {
	b.data.PlaceholderFormat = normalizePlaceholderFormat(f)
	return b
}

// Prefix adds an expression to the beginning of the query.
func (b *SelectBuilder) Prefix(sql string, args ...any) *SelectBuilder {
	return b.PrefixExpr(Expr(sql, args...))
}

// PrefixExpr adds an expression to the beginning of the query.
func (b *SelectBuilder) PrefixExpr(expr Sqlizer) *SelectBuilder {
	b.data.Prefixes = append(b.data.Prefixes, expr)
	return b
}

// Distinct adds DISTINCT to the options.
func (b *SelectBuilder) Distinct() *SelectBuilder {
	b.data.Options = append(b.data.Options, "DISTINCT")
	return b
}

// Options adds select options.
func (b *SelectBuilder) Options(options ...string) *SelectBuilder {
	b.data.Options = append(b.data.Options, options...)
	return b
}

// Columns adds result columns.
func (b *SelectBuilder) Columns(columns ...string) *SelectBuilder {
	for _, column := range columns {
		b.data.Columns = append(b.data.Columns, newPart(column))
	}
	return b
}

// RemoveColumns removes all configured result columns.
func (b *SelectBuilder) RemoveColumns() *SelectBuilder {
	b.data.Columns = nil
	return b
}

// Column adds a custom result column expression.
func (b *SelectBuilder) Column(column any, args ...any) *SelectBuilder {
	b.data.Columns = append(b.data.Columns, newPart(column, args...))
	return b
}

// From sets the FROM clause.
func (b *SelectBuilder) From(from string) *SelectBuilder {
	b.data.From = newPart(from)
	return b
}

// FromSelect sets the FROM clause to a nested select with alias.
func (b *SelectBuilder) FromSelect(from *SelectBuilder, alias string) *SelectBuilder {
	b.data.From = Alias(from, alias)
	return b
}

// JoinClause adds a raw join clause.
func (b *SelectBuilder) JoinClause(pred any, args ...any) *SelectBuilder {
	b.data.Joins = append(b.data.Joins, newPart(pred, args...))
	return b
}

// Join adds a JOIN clause.
func (b *SelectBuilder) Join(join string, args ...any) *SelectBuilder {
	return b.JoinClause("JOIN "+join, args...)
}

// LeftJoin adds a LEFT JOIN clause.
func (b *SelectBuilder) LeftJoin(join string, args ...any) *SelectBuilder {
	return b.JoinClause("LEFT JOIN "+join, args...)
}

// RightJoin adds a RIGHT JOIN clause.
func (b *SelectBuilder) RightJoin(join string, args ...any) *SelectBuilder {
	return b.JoinClause("RIGHT JOIN "+join, args...)
}

// InnerJoin adds an INNER JOIN clause.
func (b *SelectBuilder) InnerJoin(join string, args ...any) *SelectBuilder {
	return b.JoinClause("INNER JOIN "+join, args...)
}

// CrossJoin adds a CROSS JOIN clause.
func (b *SelectBuilder) CrossJoin(join string, args ...any) *SelectBuilder {
	return b.JoinClause("CROSS JOIN "+join, args...)
}

// Where adds WHERE expressions.
func (b *SelectBuilder) Where(pred any, args ...any) *SelectBuilder {
	b.data.WhereParts = append(b.data.WhereParts, newWherePart(pred, args...))
	return b
}

// GroupBy adds GROUP BY expressions.
func (b *SelectBuilder) GroupBy(groupBys ...string) *SelectBuilder {
	b.data.GroupBys = append(b.data.GroupBys, groupBys...)
	return b
}

// Having adds HAVING expressions.
func (b *SelectBuilder) Having(pred any, args ...any) *SelectBuilder {
	b.data.HavingParts = append(b.data.HavingParts, newWherePart(pred, args...))
	return b
}

// OrderByClause adds a custom ORDER BY expression.
func (b *SelectBuilder) OrderByClause(pred any, args ...any) *SelectBuilder {
	b.data.OrderByParts = append(b.data.OrderByParts, newPart(pred, args...))
	return b
}

// OrderBy adds ORDER BY expressions.
func (b *SelectBuilder) OrderBy(orderBys ...string) *SelectBuilder {
	for _, orderBy := range orderBys {
		b.data.OrderByParts = append(b.data.OrderByParts, newPart(orderBy))
	}
	return b
}

// Limit sets LIMIT.
func (b *SelectBuilder) Limit(limit uint64) *SelectBuilder {
	b.data.Limit = strconv.FormatUint(limit, 10)
	return b
}

// RemoveLimit removes LIMIT.
func (b *SelectBuilder) RemoveLimit() *SelectBuilder {
	b.data.Limit = ""
	return b
}

// Offset sets OFFSET.
func (b *SelectBuilder) Offset(offset uint64) *SelectBuilder {
	b.data.Offset = strconv.FormatUint(offset, 10)
	return b
}

// RemoveOffset removes OFFSET.
func (b *SelectBuilder) RemoveOffset() *SelectBuilder {
	b.data.Offset = ""
	return b
}

// Suffix adds an expression to the end of the query.
func (b *SelectBuilder) Suffix(sql string, args ...any) *SelectBuilder {
	return b.SuffixExpr(Expr(sql, args...))
}

// SuffixExpr adds an expression to the end of the query.
func (b *SelectBuilder) SuffixExpr(expr Sqlizer) *SelectBuilder {
	b.data.Suffixes = append(b.data.Suffixes, expr)
	return b
}

// ToSql builds the query into SQL and bound args.
func (b *SelectBuilder) ToSql() (string, []any, error) {
	sql, args, err := b.toSqlRaw()
	if err != nil {
		return "", nil, err
	}

	sql, err = b.data.PlaceholderFormat.ReplacePlaceholders(sql)
	return sql, args, err
}

// MustSql builds SQL or panics on error.
func (b *SelectBuilder) MustSql() (string, []any) {
	sql, args, err := b.ToSql()
	if err != nil {
		panic(err)
	}
	return sql, args
}

func (b *SelectBuilder) toSqlRaw() (string, []any, error) {
	return b.data.toSqlRaw()
}

func (d *selectData) toSqlRaw() (string, []any, error) {
	if len(d.Columns) == 0 {
		return "", nil, errors.New("select statements must have at least one result column")
	}

	sql := &bytes.Buffer{}
	var args []any
	var err error

	if len(d.Prefixes) > 0 {
		args, err = appendToSql(d.Prefixes, sql, " ", args)
		if err != nil {
			return "", nil, err
		}
		sql.WriteString(" ")
	}

	sql.WriteString("SELECT ")

	if len(d.Options) > 0 {
		sql.WriteString(strings.Join(d.Options, " "))
		sql.WriteString(" ")
	}

	args, err = appendToSql(d.Columns, sql, ", ", args)
	if err != nil {
		return "", nil, err
	}

	if d.From != nil {
		sql.WriteString(" FROM ")
		args, err = appendToSql([]Sqlizer{d.From}, sql, "", args)
		if err != nil {
			return "", nil, err
		}
	}

	if len(d.Joins) > 0 {
		sql.WriteString(" ")
		args, err = appendToSql(d.Joins, sql, " ", args)
		if err != nil {
			return "", nil, err
		}
	}

	if len(d.WhereParts) > 0 {
		sql.WriteString(" WHERE ")
		args, err = appendToSql(d.WhereParts, sql, " AND ", args)
		if err != nil {
			return "", nil, err
		}
	}

	if len(d.GroupBys) > 0 {
		sql.WriteString(" GROUP BY ")
		sql.WriteString(strings.Join(d.GroupBys, ", "))
	}

	if len(d.HavingParts) > 0 {
		sql.WriteString(" HAVING ")
		args, err = appendToSql(d.HavingParts, sql, " AND ", args)
		if err != nil {
			return "", nil, err
		}
	}

	if len(d.OrderByParts) > 0 {
		sql.WriteString(" ORDER BY ")
		args, err = appendToSql(d.OrderByParts, sql, ", ", args)
		if err != nil {
			return "", nil, err
		}
	}

	if d.Limit != "" {
		sql.WriteString(" LIMIT ")
		sql.WriteString(d.Limit)
	}

	if d.Offset != "" {
		sql.WriteString(" OFFSET ")
		sql.WriteString(d.Offset)
	}

	if len(d.Suffixes) > 0 {
		sql.WriteString(" ")
		args, err = appendToSql(d.Suffixes, sql, " ", args)
		if err != nil {
			return "", nil, err
		}
	}

	return sql.String(), args, nil
}
