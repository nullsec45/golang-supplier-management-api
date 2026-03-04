package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"supplier-management/domain"
	"supplier-management/dto"
	"supplier-management/internal/utility"
	"errors"
)

type StageHandler struct {
	stageService domain.StageService
}

func NewStage(
	app *fiber.App,
	stageService domain.StageService,
	authMiddleware fiber.Handler,
) {
	sh := StageHandler{
		stageService: stageService,
	}

	stage := app.Group("/stages", authMiddleware)

	stage.Get("", sh.Index)
	stage.Post("", sh.Create)
	stage.Put(":id", sh.Update)
	stage.Delete(":id", sh.Delete)
	stage.Get(":id", sh.Show)
}

func (stgh StageHandler) Index(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := stgh.stageService.Index(c)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(
			dto.CreateResponseError(http.StatusInternalServerError, err.Error()),
		)
	}

	return ctx.Status(http.StatusOK).JSON(
		dto.CreateResponseSuccessWithData("Successfully Get Data", res),
	)
}

func (stgh StageHandler) Show(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	res, err := stgh.stageService.Show(c, id)

	statusCode := http.StatusInternalServerError

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			statusCode = http.StatusNotFound
		}
		return ctx.Status(statusCode).JSON(dto.CreateResponseError(statusCode, err.Error()))
	}

	return ctx.Status(http.StatusOK).JSON(
		dto.CreateResponseSuccessWithData("Successfully Get Data", res),
	)
}

func (stgh StageHandler) Create(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.CreateStageRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(
			dto.CreateResponseErrorData(
				http.StatusBadRequest,
				"Failed created data",
				map[string]string{"body": err.Error()},
			),
		)
	}

	fails := utility.Validate(req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(
			dto.CreateResponseErrorData(
				http.StatusUnprocessableEntity,
				"Validation failed",
				fails,
			),
		)
	}

	if err := stgh.stageService.Create(c, req); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(
			dto.CreateResponseError(http.StatusInternalServerError, err.Error()),
		)
	}

	return ctx.Status(http.StatusCreated).JSON(
		dto.CreateResponseSuccess(http.StatusCreated, "Successfully created data."),
	)
}

func (stgh StageHandler) Update(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	if id == "" {
		return ctx.Status(http.StatusBadRequest).JSON(
			dto.CreateResponseError(http.StatusBadRequest, "id is required"),
		)
	}

	var req dto.UpdateStageRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(
			dto.CreateResponseErrorData(
				http.StatusBadRequest,
				"Failed updated data",
				map[string]string{"body": err.Error()},
			),
		)
	}

	fails := utility.Validate(req)
	if len(fails) > 0 {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(
			dto.CreateResponseErrorData(
				http.StatusUnprocessableEntity,
				"Validation failed",
				fails,
			),
		)
	}

	req.ID = id
	err := stgh.stageService.Update(c, req)

	statusCode := http.StatusInternalServerError

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			statusCode = http.StatusNotFound
		}
		return ctx.Status(statusCode).JSON(dto.CreateResponseError(statusCode, err.Error()))
	}

	return ctx.Status(http.StatusOK).JSON(
		dto.CreateResponseSuccess(http.StatusOK,"Successfully Updated Data"),
	)
}

func (stgh StageHandler) Delete(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	if id == "" {
		return ctx.Status(http.StatusBadRequest).JSON(
			dto.CreateResponseError(http.StatusBadRequest, "id is required"),
		)
	}

	err := stgh.stageService.Delete(c, id)
	
	statusCode := http.StatusInternalServerError

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			statusCode = http.StatusNotFound
		}
		return ctx.Status(statusCode).JSON(dto.CreateResponseError(statusCode, err.Error()))
	}

	return ctx.Status(http.StatusOK).JSON(
		dto.CreateResponseSuccess(http.StatusOK, "Successfully Deleted Data"),
	)
}
