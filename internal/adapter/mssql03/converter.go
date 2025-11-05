package mssql03

import (
	"database/sql"
	"reflect"

	mssql "github.com/denisenkom/go-mssqldb"
)

type TvpNameToType map[string]string

func FromInputParamsToSQLArgsWithTVP(in any, tvpName TvpNameToType) []any {
	var namedSlice []any

	inV := reflect.ValueOf(in).Elem()
	inT := inV.Type()

	for i := 0; i < inV.NumField(); i++ {
		field := inT.Field(i)
		value := inV.Field(i).Interface()

		tvpType, ok := tvpName[field.Name]

		if ok {
			tvpValue := FromSliceToTVP(tvpType, value)

			namedSlice = append(namedSlice, sql.Named(field.Name, tvpValue))

			continue
		}

		namedSlice = append(namedSlice, sql.Named(field.Name, value))
	}

	return namedSlice
}

func FromOutputParamsToSQLArgs(in any) []any {
	var namedSlice []any

	inV := reflect.ValueOf(in).Elem()
	inT := inV.Type()

	for i := 0; i < inV.NumField(); i++ {
		field := inT.Field(i)

		out := sql.Out{Dest: inV.Field(i).Addr().Interface()}

		namedSlice = append(namedSlice, sql.Named(field.Name, out))
	}

	return namedSlice
}

func FromSliceToTVP(name string, in any) mssql.TVP {
	return mssql.TVP{
		TypeName: name,
		Value:    in,
	}
}
