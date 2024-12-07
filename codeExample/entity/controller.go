package entity

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{
		service: service,
	}
}

func (c *Controller) Get(ctx *fiber.Ctx) error {
	entity, err := c.service.GetAllEntities()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).
			SendString(err.Error())
	}

	return ctx.JSON(entity)
}

func (c *Controller) GetByID(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil || id == 0 {
		return ctx.Status(fiber.StatusBadRequest).
			SendString("id is required")
	}

	entity, err := c.service.GetEntityByID(id)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).
			SendString(err.Error())
	}

	return ctx.JSON(entity)
}

func (c *Controller) Post(ctx *fiber.Ctx) error {
	entity := new(Entity)
	if err := ctx.BodyParser(entity); err != nil {
		return ctx.Status(fiber.StatusBadRequest).
			SendString(err.Error())
	}

	err := c.service.CreateEntity(entity)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).
			SendString(err.Error())
	}

	return ctx.JSON(entity)
}

func (c *Controller) Put(ctx *fiber.Ctx) error {
	entity := new(Entity)
	if err := ctx.BodyParser(entity); err != nil {
		return ctx.Status(fiber.StatusBadRequest).
			SendString(err.Error())
	}

	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil || id == 0 {
		return ctx.Status(fiber.StatusBadRequest).
			SendString("id is required")
	}

	entity.ID = id
	err = c.service.UpdateEntity(entity)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).
			SendString(err.Error())
	}

	return ctx.JSON(entity)
}

func (c *Controller) Delete(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil || id == 0 {
		return ctx.Status(fiber.StatusBadRequest).
			SendString("id is required")
	}

	err = c.service.DeleteEntity(id)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).
			SendString(err.Error())
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}
