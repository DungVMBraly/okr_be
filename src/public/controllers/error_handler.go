package controllers

import "github.com/gofiber/fiber/v2"

// Error handles error responses
func Error(c *fiber.Ctx, code int, message string) error {
	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error":   message,
	})
}

// Success creates a success response
func Success(c *fiber.Ctx, data interface{}) error {
	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

// Success201 creates a 201 Created success response (use for POST that creates a resource)
func Success201(c *fiber.Ctx, data interface{}) error {
	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

// SuccessWithPagination creates a paginated success response
func SuccessWithPagination(c *fiber.Ctx, data interface{}, total int64, page, pageSize int) error {
	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"data":    data,
		"meta": fiber.Map{
			"total":      total,
			"page":       page,
			"page_size":  pageSize,
			"total_page": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}
