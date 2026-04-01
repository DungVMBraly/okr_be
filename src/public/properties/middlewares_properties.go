package properties

import (
	"github.com/golibs-starter/golib/config"
)

type MiddlewaresProperties struct {
	AuthenticationEnabled bool   `mapstructure:"authentication_enabled" default:"true"`
	SSORequiredAudience   string `mapstructure:"sso_required_audience" default:""`
	SSORequiredIssuer     string `mapstructure:"sso_required_issuer" default:""`
	SSOClockSkewSeconds   int64  `mapstructure:"sso_clock_skew_seconds" default:"60"`
	SSOJWKSUri            string `mapstructure:"sso_jwks_uri" default:""`
}

func NewMiddlewaresProperties(loader config.Loader) (*MiddlewaresProperties, error) {
	props := &MiddlewaresProperties{}
	err := loader.Bind(props)
	return props, err
}

func (t MiddlewaresProperties) Prefix() string {
	return "app.middlewares"
}
