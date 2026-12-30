package validator

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// Bind lowercase aliases only for fields without an explicit form name.
// Work on a copy so logging and other middleware see the original request.
func bindQuery(c *gin.Context, obj any) error {
	values, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		return NewRequestError(errors.New("invalid query string"))
	}
	typ := reflect.TypeOf(obj)
	if typ != nil && typ.Kind() == reflect.Pointer && typ.Elem().Kind() == reflect.Struct {
		typ = typ.Elem()
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			if !f.IsExported() || f.Anonymous {
				continue
			}
			if name, _, _ := strings.Cut(f.Tag.Get("form"), ","); name != "" {
				continue
			}
			key := strings.ToLower(f.Name)
			if key == f.Name || !values.Has(key) {
				continue
			}
			if values.Has(f.Name) {
				return NewRequestError(errors.New("conflicting query parameters: " + f.Name + " and " + key))
			}
			values[f.Name] = values[key]
		}
	}
	if err := binding.MapFormWithTag(obj, values, "form"); err != nil {
		return err
	}
	if binding.Validator == nil {
		return nil
	}
	return binding.Validator.ValidateStruct(obj)
}

// DELETE keeps query binding by default. A JSON body must be unambiguous.
func bindDelete(c *gin.Context, obj any) error {
	if c.ContentType() == binding.MIMEJSON && c.Request.Body != nil && c.Request.Body != http.NoBody && c.Request.ContentLength != 0 {
		if c.Request.URL.RawQuery != "" {
			return NewRequestError(errors.New("use either a query or a JSON body for DELETE"))
		}
		return c.ShouldBindJSON(obj)
	}
	return bindQuery(c, obj)
}
