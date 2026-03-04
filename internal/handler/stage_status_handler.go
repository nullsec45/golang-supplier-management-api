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

type StageStatusHandler struct {
	stageStatusService domain.StageStatusService
}

func NewStageStatus(
	app *fiber.App,
	stageStatusService domain.StageStatusService,
	authMiddleware fiber.Handler,
) {
	ssh := StageStatusHandler{
		stageStatusService: stageStatusService,
	}

	stageStatus := app.Group("/stage-statuses", authMiddleware)

	stageStatus.Get("", ssh.Index)
	stageStatus.Post("", ssh.Create)
	stageStatus.Put(":id", ssh.Update)
	stageStatus.Delete(":id", ssh.Delete)
	stageStatus.Get(":id", ssh.Show)
}

func (stgh StageStatusHandler) Index(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := stgh.stageStatusService.Index(c)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(
			dto.CreateResponseError(http.StatusInternalServerError, err.Error()),
		)
	}

	return ctx.Status(http.StatusOK).JSON(
		dto.CreateResponseSuccessWithData("Successfully Get Data", res),
	)
}

func (stgh StageStatusHandler) Show(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	res, err := stgh.stageStatusService.Show(c, id)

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

func (stgh StageStatusHandler) Create(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	var req dto.CreateStageStatusRequest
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

	if err := stgh.stageStatusService.Create(c, req); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(
			dto.CreateResponseError(http.StatusInternalServerError, err.Error()),
		)
	}

	return ctx.Status(http.StatusCreated).JSON(
		dto.CreateResponseSuccess(http.StatusCreated, "Successfully created data."),
	)
}

func (stgh StageStatusHandler) Update(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	if id == "" {
		return ctx.Status(http.StatusBadRequest).JSON(
			dto.CreateResponseError(http.StatusBadRequest, "id is required"),
		)
	}

	var req dto.UpdateStageStatusRequest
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
	err := stgh.stageStatusService.Update(c, req)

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

func (stgh StageStatusHandler) Delete(ctx *fiber.Ctx) error {
	c, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	id := ctx.Params("id")
	if id == "" {
		return ctx.Status(http.StatusBadRequest).JSON(
			dto.CreateResponseError(http.StatusBadRequest, "id is required"),
		)
	}

	err := stgh.stageStatusService.Delete(c, id)
	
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
