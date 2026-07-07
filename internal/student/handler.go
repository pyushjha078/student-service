package student

import (
	"errors"
	"net/http"

	"github.com/Pyushj/student-service/internal/domain"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(router fiber.Router) {
	router.Get("/health", h.health)
	router.Post("/students", h.createStudent)
	router.Get("/students", h.listStudents)
	router.Get("/students/:id", h.getStudentByID)
	router.Delete("/students/:id", h.deleteStudent)
}

func (h *Handler) health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
	})
}

func (h *Handler) createStudent(c *fiber.Ctx) error {
	var input domain.CreateStudentInput
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(http.StatusBadRequest, "invalid request body")
	}

	student, err := h.service.Create(c.UserContext(), input)
	if err != nil {
		return translateError(err)
	}

	return c.Status(http.StatusCreated).JSON(student)
}

func (h *Handler) listStudents(c *fiber.Ctx) error {
	students, err := h.service.List(c.UserContext())
	if err != nil {
		return translateError(err)
	}

	return c.JSON(students)
}

func (h *Handler) getStudentByID(c *fiber.Ctx) error {
	student, err := h.service.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return translateError(err)
	}

	return c.JSON(student)
}

func (h *Handler) deleteStudent(c *fiber.Ctx) error {
	if err := h.service.Delete(c.UserContext(), c.Params("id")); err != nil {
		return translateError(err)
	}

	return c.SendStatus(http.StatusNoContent)
}

func translateError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return fiber.NewError(http.StatusNotFound, err.Error())
	case errors.Is(err, ErrEmailTaken):
		return fiber.NewError(http.StatusConflict, err.Error())
	case errors.Is(err, ErrInvalidPayload):
		return fiber.NewError(http.StatusBadRequest, err.Error())
	default:
		return fiber.NewError(http.StatusInternalServerError, "internal server error")
	}
}
