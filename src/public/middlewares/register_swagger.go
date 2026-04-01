package middlewares

import (
	_ "github.com/BralyVN/okrs-api/docs" // Import để init() được gọi
	publicProps "github.com/BralyVN/okrs-api/properties"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/swaggo/swag"
)

// RegisterSwagger đăng ký route Swagger nếu được bật trong cấu hình.
func RegisterSwagger(
	app *fiber.App,
	props *publicProps.SwaggerProperties) {
	if props == nil || !props.Enabled {
		return
	}

	// Serve swagger.json từ docs package
	app.Get("/swagger/doc.json", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "application/json")
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("Access-Control-Allow-Methods", "GET")
		// Use "swagger" as instance name (matching SwaggerInfo.InfoInstanceName)
		doc, err := swag.ReadDoc("swagger")
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to read swagger doc", "details": err.Error()})
		}
		return c.SendString(doc)
	})

	// Swagger UI sẽ phục vụ tại /swagger/index.html
	// HandlerDefault sẽ tự động load swagger.json từ /swagger/doc.json
	// Đảm bảo route này được đăng ký SAU route /swagger/doc.json
	app.Get("/swagger/*", swagger.HandlerDefault)

	// Log để debug
	// fmt.Println("Swagger registered at /swagger/index.html")
}
