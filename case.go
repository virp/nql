package nql

import (
	"bytes"
	"errors"
)

// CaseBuilder builds SQL CASE expressions.
type CaseBuilder struct {
	data caseData
}

type whenPart struct {
	when Sqlizer
	then Sqlizer
}

type caseData struct {
	What      Sqlizer
	WhenParts []whenPart
	Else      Sqlizer
}

// Case creates a new CASE builder.
func Case(what ...any) *CaseBuilder {
	b := &CaseBuilder{}

	switch len(what) {
	case 0:
	case 1:
		b.what(what[0])
	default:
		b.what(newPart(what[0], what[1:]...))
	}

	return b
}

// ToSql renders the CASE expression into SQL.
func (b *CaseBuilder) ToSql() (string, []any, error) {
	return b.data.ToSql()
}

// MustSql renders SQL or panics on error.
func (b *CaseBuilder) MustSql() (string, []any) {
	sql, args, err := b.ToSql()
	if err != nil {
		panic(err)
	}

	return sql, args
}

func (b *CaseBuilder) what(expr any) {
	b.data.What = newPart(expr)
}

// When adds a WHEN ... THEN ... clause.
func (b *CaseBuilder) When(when, then any) *CaseBuilder {
	b.data.WhenParts = append(b.data.WhenParts, whenPart{
		when: newPart(when),
		then: newPart(then),
	})
	return b
}

// Else sets the ELSE clause.
func (b *CaseBuilder) Else(expr any) *CaseBuilder {
	b.data.Else = newPart(expr)
	return b
}

func (d *caseData) ToSql() (string, []any, error) {
	if len(d.WhenParts) == 0 {
		return "", nil, errors.New("case expression must contain at lease one WHEN clause")
	}

	buf := sqlizerBuffer{}
	buf.WriteString("CASE ")
	if d.What != nil {
		buf.WriteSql(d.What)
	}

	for _, part := range d.WhenParts {
		buf.WriteString("WHEN ")
		buf.WriteSql(part.when)
		buf.WriteString("THEN ")
		buf.WriteSql(part.then)
	}

	if d.Else != nil {
		buf.WriteString("ELSE ")
		buf.WriteSql(d.Else)
	}

	buf.WriteString("END")
	return buf.ToSql()
}

type sqlizerBuffer struct {
	bytes.Buffer
	args []any
	err  error
}

func (b *sqlizerBuffer) WriteSql(item Sqlizer) {
	if b.err != nil {
		return
	}

	var sql string
	var args []any
	sql, args, b.err = nestedToSql(item)
	if b.err != nil {
		return
	}

	b.WriteString(sql)
	b.WriteByte(' ')
	b.args = append(b.args, args...)
}

func (b *sqlizerBuffer) ToSql() (string, []any, error) {
	return b.String(), b.args, b.err
}
