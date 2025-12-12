// handlers/material.go
package handlers

import (
	"catalog-api/models"
	"catalog-api/store"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type MaterialHandler struct {
	store *store.CatalogStore
}

func NewMaterialHandler(s *store.CatalogStore) *MaterialHandler {
	return &MaterialHandler{store: s}
}

func (h *MaterialHandler) GetAll(c *fiber.Ctx) error {
	materials := h.store.GetAllMaterials()

	sortBy := c.Query("sort")
	if sortBy != "" {
		materials = h.store.SortMaterials(materials, sortBy)
	}

	return c.JSON(materials)
}

func (h *MaterialHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	m, ok := h.store.GetMaterialByID(id)
	if !ok {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Material not found"})
	}
	return c.JSON(m)
}

func (h *MaterialHandler) Create(c *fiber.Ctx) error {
	var m models.Material
	if err := c.BodyParser(&m); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	if m.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Name is required"})
	}

	if err := h.store.AddMaterial(m); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// Обновляем m, чтобы вернуть ID и дату
	m, _ = h.store.GetMaterialByID(m.ID)
	return c.Status(http.StatusCreated).JSON(m)
}

func (h *MaterialHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	_, exists := h.store.GetMaterialByID(id)
	if !exists {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Material not found"})
	}

	var m models.Material
	if err := c.BodyParser(&m); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	if err := h.store.UpdateMaterial(id, m); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	updated, _ := h.store.GetMaterialByID(id)
	return c.JSON(updated)
}

func (h *MaterialHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.store.DeleteMaterial(id); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Material not found"})
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *MaterialHandler) Search(c *fiber.Ctx) error {
	keyword := c.Query("q")
	if keyword == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Query parameter 'q' is required"})
	}
	results := h.store.SearchMaterials(keyword)
	return c.JSON(results)
}

func (h *MaterialHandler) Filter(c *fiber.Ctx) error {
	materialType := c.Query("type")
	topic := c.Query("topic")
	author := c.Query("author")
	difficulty := c.Query("difficulty")

	results := h.store.FilterMaterials(materialType, topic, author, difficulty)

	sortBy := c.Query("sort")
	if sortBy != "" {
		results = h.store.SortMaterials(results, sortBy)
	}

	return c.JSON(results)
}

func (h *MaterialHandler) Statistics(c *fiber.Ctx) error {
	stats := h.store.GetStatistics()
	total := len(h.store.GetAllMaterials())
	stats["total"] = map[string]int{"count": total}
	return c.JSON(stats)
}
