package properties

import (
	"github.com/golibs-starter/golib/config"
)

type SwaggerProperties struct {
	Enabled bool `mapstructure:"enabled" default:"false"`
}

func NewSwaggerProperties(loader config.Loader) (*SwaggerProperties, error) {
	props := &SwaggerProperties{}
	err := loader.Bind(props)
	return props, err
}

func (t SwaggerProperties) Prefix() string {
	return "app.swagger"
}
