package middlewares

import (
	"context"
	"strings"
	"time"

	"github.com/BralyVN/okrs-api/properties"
	"github.com/gofiber/fiber/v2"
	"github.com/golibs-starter/golib/exception"
	"github.com/lestrrat-go/jwx/v2/jwk"
	jwxjwt "github.com/lestrrat-go/jwx/v2/jwt"
)

func parseJWT(tokenString string, keySet jwk.Set, skewSeconds int64) (jwxjwt.Token, error) {
	skew := time.Duration(skewSeconds) * time.Second
	return jwxjwt.ParseString(tokenString,
		jwxjwt.WithKeySet(keySet),
		jwxjwt.WithValidate(true),
		jwxjwt.WithAcceptableSkew(skew),
	)
}

// PolicyValidator defines a custom validation function for claims
type PolicyValidator func(claims map[string]interface{}, headers map[string]string) error

// PolicyBuilder helps build custom authorization policies
type PolicyBuilder struct {
	validators []PolicyValidator
}

// NewPolicyBuilder creates a new policy builder
func NewPolicyBuilder() *PolicyBuilder {
	return &PolicyBuilder{validators: []PolicyValidator{}}
}

// RequireClaim adds a validator that requires a specific claim to exist and match value
func (pb *PolicyBuilder) RequireClaim(claimKey string, expectedValue interface{}) *PolicyBuilder {
	pb.validators = append(pb.validators, func(claims map[string]interface{}, headers map[string]string) error {
		actualValue, exists := claims[claimKey]
		if !exists {
			return exception.New(403, "missing claim: "+claimKey)
		}
		if actualValue != expectedValue {
			return exception.New(403, "invalid claim value for: "+claimKey)
		}
		return nil
	})
	return pb
}

// RequireClaimContains adds a validator that requires a claim to contain a specific value
func (pb *PolicyBuilder) RequireClaimContains(claimKey string, expectedValue interface{}) *PolicyBuilder {
	pb.validators = append(pb.validators, func(claims map[string]interface{}, headers map[string]string) error {
		actualValue, exists := claims[claimKey]
		if !exists {
			return exception.New(403, "missing claim: "+claimKey)
		}
		if arr, ok := actualValue.([]interface{}); ok {
			for _, v := range arr {
				if v == expectedValue {
					return nil
				}
			}
		}
		return exception.New(403, "claim does not contain required value: "+claimKey)
	})
	return pb
}

// RequireHeader adds a validator that requires a specific header to exist
func (pb *PolicyBuilder) RequireHeader(headerKey string, expectedValue ...string) *PolicyBuilder {
	pb.validators = append(pb.validators, func(claims map[string]interface{}, headers map[string]string) error {
		actualValue, exists := headers[headerKey]
		if !exists {
			return exception.New(403, "missing header: "+headerKey)
		}
		if len(expectedValue) > 0 {
			for _, ev := range expectedValue {
				if actualValue == ev {
					return nil
				}
			}
			return exception.New(403, "invalid header value for: "+headerKey)
		}
		return nil
	})
	return pb
}

// RequireDepartmentPermission adds a validator for department-based permissions
func (pb *PolicyBuilder) RequireDepartmentPermission(requiredPermissions ...string) *PolicyBuilder {
	pb.validators = append(pb.validators, func(claims map[string]interface{}, headers map[string]string) error {
		deptHeader := headers["department_ids"]
		if deptHeader == "" {
			return exception.New(403, "missing department_ids header")
		}

		parts := strings.Split(deptHeader, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		rp, ok := claims["role_permission"].(map[string]interface{})
		if !ok {
			return exception.New(403, "missing role_permission")
		}
		for _, dep := range parts {
			if v, ok := rp[dep]; ok {
				if arr, ok := v.([]interface{}); ok {
					permSet := map[string]bool{}
					for _, p := range arr {
						if s, ok := p.(string); ok {
							permSet[s] = true
						}
					}
					okAll := true
					for _, req := range requiredPermissions {
						if !permSet[req] {
							okAll = false
							break
						}
					}
					if okAll {
						return nil
					}
				}
			}
		}
		return exception.New(403, "insufficient permissions")
	})
	return pb
}

// RequireCustom adds a custom validator function
func (pb *PolicyBuilder) RequireCustom(validator PolicyValidator) *PolicyBuilder {
	pb.validators = append(pb.validators, validator)
	return pb
}

// Build creates the final policy middleware for Fiber.
func (pb *PolicyBuilder) Build() fiber.Handler {
	return func(c *fiber.Ctx) error {
		claimsVal := c.Locals("claims")
		if claimsVal == nil {
			return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, "missing claims")))
		}
		claims, ok := claimsVal.(map[string]interface{})
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, "invalid claims")))
		}
		headers := make(map[string]string)
		for k, v := range c.GetReqHeaders() {
			if len(v) > 0 {
				headers[strings.ToLower(k)] = v[0]
			}
		}
		for _, validator := range pb.validators {
			if err := validator(claims, headers); err != nil {
				return c.Status(fiber.StatusForbidden).JSON(errorBody(err))
			}
		}
		return c.Next()
	}
}

func RequirePermissions(permissions ...string) fiber.Handler {
	return NewPolicyBuilder().RequireDepartmentPermission(permissions...).Build()
}

func RequireCompany(companyID string) fiber.Handler {
	return NewPolicyBuilder().RequireClaimContains("company_ids", companyID).Build()
}

func RequireEmail(email string) fiber.Handler {
	return NewPolicyBuilder().RequireClaim("email", email).Build()
}

// errorBody chuẩn hoá body lỗi đơn giản cho Fiber.
func errorBody(err error) map[string]interface{} {
	return map[string]interface{}{
		"error": err.Error(),
	}
}

func AuthenticateSSO(props *properties.MiddlewaresProperties) fiber.Handler {
	bgCtx := context.Background()
	cache := jwk.NewCache(bgCtx)
	_ = cache.Register(props.SSOJWKSUri, jwk.WithMinRefreshInterval(15*time.Minute))

	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, "missing access token")))
		}
		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, "invalid token format")))
		}
		tokenString := strings.TrimPrefix(authHeader, prefix)

		ctx := context.Background()
		keySet, err := cache.Get(ctx, props.SSOJWKSUri)
		if err != nil {
			return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, "failed to fetch JWKS: "+err.Error())))
		}

		token, err := parseJWT(tokenString, keySet, props.SSOClockSkewSeconds)
		if err != nil {
			return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, err.Error())))
		}

		// Convert to map for compatibility
		claims := make(map[string]interface{})
		for k, v := range token.PrivateClaims() {
			claims[k] = v
		}
		// Add standard claims
		if iss, ok := token.Get("iss"); ok {
			claims["iss"] = iss
		}
		if sub, ok := token.Get("sub"); ok {
			claims["sub"] = sub
		}
		if aud, ok := token.Get("aud"); ok {
			claims["aud"] = aud
		}
		if exp, ok := token.Get("exp"); ok {
			claims["exp"] = exp
		}
		if nbf, ok := token.Get("nbf"); ok {
			claims["nbf"] = nbf
		}
		if iat, ok := token.Get("iat"); ok {
			claims["iat"] = iat
		}
		if jti, ok := token.Get("jti"); ok {
			claims["jti"] = jti
		}
		if aud, ok := token.Get("aud"); ok {
			claims["aud"] = aud
		}

		// Validate issuer if configured
		if props.SSORequiredIssuer != "" {
			if iss, ok := claims["iss"].(string); !ok || iss != props.SSORequiredIssuer {
				return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, "invalid issuer")))
			}
		}
		// Validate audience contains required value
		requiredAud := props.SSORequiredAudience
		if requiredAud != "" {
			validAud := false

			switch v := claims["aud"].(type) {
			case string:
				if v == requiredAud {
					validAud = true
				}
			case []string:
				for _, s := range v {
					if s == requiredAud {
						validAud = true
						break
					}
				}
			case []interface{}:
				for _, s := range v {
					if str, ok := s.(string); ok && str == requiredAud {
						validAud = true
						break
					}
				}
			}

			if !validAud {
				return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(401, "invalid audience")))
			}
		}

		if _, ok := claims["jti"].(string); !ok {
			return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, "missing jti")))
		}
		if tt, ok := claims["token_type"].(string); !ok || tt == "" {
			return c.Status(fiber.StatusForbidden).JSON(errorBody(exception.New(403, "missing token_type")))
		}

		// Ensure username is extracted if present in token
		if username, ok := token.Get("username"); ok {
			claims["username"] = username
		}

		// Set context user and claims
		if sub, ok := claims["sub"].(string); ok {
			c.Locals("userID", sub)
		}
		c.Locals("claims", claims)
		return c.Next()
	}
}

// TryAuthenticateSSO attempts to authenticate via SSO but does NOT reject requests without/with invalid token.
// - Nếu không có Authorization header: bỏ qua, không set claims.
// - Nếu token không hợp lệ: bỏ qua, không set claims.
// Chỉ khi token hợp lệ thì mới set claims vào context.
func TryAuthenticateSSO(props *properties.MiddlewaresProperties) fiber.Handler {
	bgCtx := context.Background()
	cache := jwk.NewCache(bgCtx)
	_ = cache.Register(props.SSOJWKSUri, jwk.WithMinRefreshInterval(15*time.Minute))

	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			// Không có token -> cho qua như guest
			return c.Next()
		}
		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			// Token sai format -> bỏ qua
			return c.Next()
		}
		tokenString := strings.TrimPrefix(authHeader, prefix)

		ctx := context.Background()
		keySet, err := cache.Get(ctx, props.SSOJWKSUri)
		if err != nil {
			// Lỗi JWKS -> bỏ qua
			return c.Next()
		}

		token, err := parseJWT(tokenString, keySet, props.SSOClockSkewSeconds)
		if err != nil {
			// Token không hợp lệ -> bỏ qua
			return c.Next()
		}

		// Convert to map for compatibility
		claims := make(map[string]interface{})
		for k, v := range token.PrivateClaims() {
			claims[k] = v
		}
		// Add standard claims
		if iss, ok := token.Get("iss"); ok {
			claims["iss"] = iss
		}
		if sub, ok := token.Get("sub"); ok {
			claims["sub"] = sub
		}
		if aud, ok := token.Get("aud"); ok {
			claims["aud"] = aud
		}
		if exp, ok := token.Get("exp"); ok {
			claims["exp"] = exp
		}
		if nbf, ok := token.Get("nbf"); ok {
			claims["nbf"] = nbf
		}
		if iat, ok := token.Get("iat"); ok {
			claims["iat"] = iat
		}
		if jti, ok := token.Get("jti"); ok {
			claims["jti"] = jti
		}
		if aud, ok := token.Get("aud"); ok {
			claims["aud"] = aud
		}

		// Validate issuer if configured
		if props.SSORequiredIssuer != "" {
			if iss, ok := claims["iss"].(string); !ok || iss != props.SSORequiredIssuer {
				return c.Next()
			}
		}
		// Validate audience contains required value
		requiredAud := props.SSORequiredAudience
		if requiredAud != "" {
			validAud := false

			switch v := claims["aud"].(type) {
			case string:
				if v == requiredAud {
					validAud = true
				}
			case []string:
				for _, s := range v {
					if s == requiredAud {
						validAud = true
						break
					}
				}
			case []interface{}:
				for _, s := range v {
					if str, ok := s.(string); ok && str == requiredAud {
						validAud = true
						break
					}
				}
			}

			if !validAud {
				return c.Next()
			}
		}

		if _, ok := claims["jti"].(string); !ok {
			return c.Next()
		}
		if tt, ok := claims["token_type"].(string); !ok || tt == "" {
			return c.Next()
		}

		// Ensure username is extracted if present in token
		if username, ok := token.Get("username"); ok {
			claims["username"] = username
		}

		// Set context user and claims
		if sub, ok := claims["sub"].(string); ok {
			c.Locals("userID", sub)
		}
		c.Locals("claims", claims)
		return c.Next()
	}
}
