package properties

import (
	"github.com/golibs-starter/golib/config"
)

type TLSProperties struct {
	Enabled  bool   `mapstructure:"enabled" default:"false"`
	CertFile string `mapstructure:"cert_file"`
	KeyFile  string `mapstructure:"key_file"`
}

func NewTLSProperties(loader config.Loader) (*TLSProperties, error) {
	props := &TLSProperties{}
	err := loader.Bind(props)
	return props, err
}

func (t TLSProperties) Prefix() string {
	return "app.tls"
}
