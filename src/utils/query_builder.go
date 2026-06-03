package models

import (
	"time"
	"strings"
)

func init() {
}

type QueryBuilder struct {
	Query    string
	Args     []interface{}
	Page     int
	PageSize int
	OrderBy  string
	Order    string
}

func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		Query:    "",
		Args:     make([]interface{}, 0),
		Page:     1,
		PageSize: 10,
		OrderBy:  "id",
		Order:    "DESC",
	}
}

func (qb *QueryBuilder) Select(columns string) *QueryBuilder {
	qb.Query = "SELECT " + columns + " "
	return qb
}

func (qb *QueryBuilder) From(table string) *QueryBuilder {
	qb.Query += "FROM " + table + " "
	return qb
}

func (qb *QueryBuilder) Where(condition string, args ...interface{}) *QueryBuilder {
	if !strings.Contains(qb.Query, "WHERE") {
		qb.Query += "WHERE " + condition + " "
	} else {
		qb.Query += "AND " + condition + " "
	}
	qb.Args = append(qb.Args, args...)
	return qb
}

func (qb *QueryBuilder) Order(orderBy, order string) *QueryBuilder {
	qb.OrderBy = orderBy
	qb.Order = order
	qb.Query += "ORDER BY " + orderBy + " " + order + " "
	return qb
}

func (qb *QueryBuilder) Limit(limit int) *QueryBuilder {
	qb.Query += fmt.Sprintf("LIMIT %d ", limit)
	return qb
}

func (qb *QueryBuilder) Offset(offset int) *QueryBuilder {
	qb.Query += fmt.Sprintf("OFFSET %d ", offset)
	return qb
}

func (qb *QueryBuilder) ToSQL() string {
	return strings.TrimSpace(qb.Query)
}
