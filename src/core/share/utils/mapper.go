package utils

import (
	"fmt"
	"reflect"
	"strings"
)

type Mapper struct {
	fieldMappings map[string]string
}

func NewMapper() *Mapper {
	return &Mapper{
		fieldMappings: make(map[string]string),
	}
}

func (m *Mapper) MapProperty(mapping string) {
	parts := strings.Split(mapping, "=")
	if len(parts) != 2 {
		fmt.Println("Invalid mapping:", mapping)
		return
	}

	srcField := strings.TrimSpace(parts[0])
	dstField := strings.TrimSpace(parts[1])
	m.fieldMappings[srcField] = dstField
}

func (m *Mapper) MapStruct(src interface{}, dst interface{}) {
	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst)

	if srcVal.Kind() == reflect.Ptr {
		srcVal = srcVal.Elem()
	}
	if dstVal.Kind() == reflect.Ptr {
		dstVal = dstVal.Elem()
	}

	// Slice to slice
	if srcVal.Kind() == reflect.Slice && dstVal.Kind() == reflect.Slice {
		dstSlice := reflect.MakeSlice(dstVal.Type(), 0, srcVal.Len())
		for i := 0; i < srcVal.Len(); i++ {
			srcItem := srcVal.Index(i)
			dstItem := reflect.New(dstVal.Type().Elem()).Elem()
			m.MapStruct(srcItem.Interface(), dstItem.Addr().Interface())
			dstSlice = reflect.Append(dstSlice, dstItem)
		}
		dstVal.Set(dstSlice)
		return
	}

	// Struct to struct
	for i := 0; i < srcVal.NumField(); i++ {
		srcField := srcVal.Type().Field(i)
		srcFieldVal := srcVal.Field(i)

		// Nếu là embedded struct (anonymous), map đệ quy
		if srcField.Anonymous && srcFieldVal.Kind() == reflect.Struct {
			m.MapStruct(srcFieldVal.Interface(), dst)
			continue
		}

		dstFieldName := m.fieldMappings[srcField.Name]
		if dstFieldName == "" {
			dstFieldName = srcField.Name
		}

		dstFieldVal := dstVal.FieldByName(dstFieldName)
		if !dstFieldVal.IsValid() || !dstFieldVal.CanSet() {
			continue
		}

		// Slice of struct -> map từng phần tử
		if srcFieldVal.Kind() == reflect.Slice && srcFieldVal.Type().Elem().Kind() == reflect.Struct {
			dstSlice := reflect.MakeSlice(dstFieldVal.Type(), 0, srcFieldVal.Len())
			for j := 0; j < srcFieldVal.Len(); j++ {
				elemSrc := srcFieldVal.Index(j)
				elemDst := reflect.New(dstFieldVal.Type().Elem()).Elem()
				m.MapStruct(elemSrc.Interface(), elemDst.Addr().Interface())
				dstSlice = reflect.Append(dstSlice, elemDst)
			}
			dstFieldVal.Set(dstSlice)
		} else if srcFieldVal.Type().AssignableTo(dstFieldVal.Type()) {
			dstFieldVal.Set(srcFieldVal)
		}
	}
}
