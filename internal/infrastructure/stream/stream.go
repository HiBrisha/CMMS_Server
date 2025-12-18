package stream

import (
	"database/sql"
	"fmt"
	"reflect"
)

// ReadRowsToStructs reads *sql.Rows and maps them into a slice of any struct.
func ReadRows(rows *sql.Rows, structType reflect.Type) ([]interface{}, error) {
	defer rows.Close()

	var results []interface{}

	// Get column names from rows
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		// Create a new instance of the dynamic struct
		obj := reflect.New(structType).Elem()

		// Prepare a slice to hold column values
		fields := make([]interface{}, len(columns))

		for i := range fields {
			field := obj.Field(i)
			if !field.IsValid() || !field.CanSet() {
				return nil, fmt.Errorf("field %d is not valid or cannot be set", i)
			}

			// Handle NULL values by using sql.Null* types
			switch field.Kind() {
			case reflect.String:
				fields[i] = new(sql.NullString)
			case reflect.Int, reflect.Int64:
				fields[i] = new(sql.NullInt64)
			case reflect.Float32, reflect.Float64:
				fields[i] = new(sql.NullFloat64)
			case reflect.Bool:
				fields[i] = new(sql.NullBool)
			default:
				fields[i] = field.Addr().Interface()
			}
		}

		// Scan the row into the struct fields
		if err := rows.Scan(fields...); err != nil {
			return nil, err
		}

		// Map sql.Null* values back to the struct fields
		for i, field := range fields {
			value := reflect.ValueOf(field).Elem()
			if value.Kind() == reflect.Struct && value.Type().Name() == "NullString" {
				if value.FieldByName("Valid").Bool() {
					obj.Field(i).SetString(value.FieldByName("String").String())
				} else {
					obj.Field(i).SetString("") // Set empty string for NULL values
				}
			} else if value.Kind() == reflect.Struct && value.Type().Name() == "NullInt64" {
				if value.FieldByName("Valid").Bool() {
					obj.Field(i).SetInt(value.FieldByName("Int64").Int())
				} else {
					obj.Field(i).SetInt(0) // Set 0 for NULL values
				}
			} else if value.Kind() == reflect.Struct && value.Type().Name() == "NullFloat64" {
				if value.FieldByName("Valid").Bool() {
					obj.Field(i).SetFloat(value.FieldByName("Float64").Float())
				} else {
					obj.Field(i).SetFloat(0.0) // Set 0.0 for NULL values
				}
			} else if value.Kind() == reflect.Struct && value.Type().Name() == "NullBool" {
				if value.FieldByName("Valid").Bool() {
					obj.Field(i).SetBool(value.FieldByName("Bool").Bool())
				} else {
					obj.Field(i).SetBool(false) // Set false for NULL values
				}
			}
		}

		// Append the populated struct to the results
		results = append(results, obj.Interface())
	}

	return results, nil
}
