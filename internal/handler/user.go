package handler

import (
	"context"
	"fmt"
	"net/http"
	"smartbyteAcademy/domain"
	"smartbyteAcademy/dto"
	"time"

	"github.com/gofiber/fiber/v3"
)

type UserHandler struct {
	service domain.UserService
}

func NewUserHandler(service domain.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (h *UserHandler) Create(ctx fiber.Ctx) error {
	// waktu untuk timeout request
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var user dto.CreateUser
	if err := ctx.Bind().Body(&user); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	fmt.Println("Create user:", user)

	if err := h.service.Create(c, user); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(fiber.Map{"message": "User created successfully"})
}

func (h *UserHandler) GetAll(ctx fiber.Ctx) error {
	// waktu untuk timeout request
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	user, err := h.service.GetAll(c)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(http.StatusOK).JSON(user)
}

func (h *UserHandler) GetById(ctx fiber.Ctx) error {
	// waktu untuk timeout request
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	id := ctx.Params("id")
	user, err := h.service.GetById(c, id)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(http.StatusOK).JSON(user)
}

func (h *UserHandler) Update(ctx fiber.Ctx) error {
	// waktu untuk timeout request
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var user dto.UpdateUser
	if err := ctx.Bind().Body(&user); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := h.service.Update(c, user); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(http.StatusOK).JSON(fiber.Map{"message": "User Berhasil diupdate"})
}

func (h *UserHandler) Delete(ctx fiber.Ctx) error {
	// waktu untuk timeout request
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	id := ctx.Params("id")
	if err := h.service.Delete(c, id); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(http.StatusOK).JSON(fiber.Map{"message": "User Berhasil dihapus"})
}
