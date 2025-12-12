// handlers/auth.go
package handlers

import (
	"catalog-api/models"
	"catalog-api/store"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	store *store.CatalogStore
}

func NewAuthHandler(s *store.CatalogStore) *AuthHandler {
	return &AuthHandler{store: s}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Username and password required"})
	}

	if err := h.store.RegisterUser(req.Username, req.Password); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "User registered successfully"})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	if err := h.store.AuthenticateUser(req.Username, req.Password); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	// В реальном проекте здесь был бы JWT, но для простоты — OK
	return c.JSON(fiber.Map{
		"message": "Login successful",
		"user":    req.Username,
	})
}