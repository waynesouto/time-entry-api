package http

import (
	"github.com/waynesouto/time-entry-api/internal/application/event"
	"github.com/waynesouto/time-entry-api/internal/application/project"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type SwaggerUserPage struct {
	Data       []user.User    `json:"data"`
	Pagination dto.Pagination `json:"pagination"`
}

type SwaggerProjectPage struct {
	Data       []project.Project `json:"data"`
	Pagination dto.Pagination    `json:"pagination"`
}

type SwaggerEventPage struct {
	Data       []event.Event  `json:"data"`
	Pagination dto.Pagination `json:"pagination"`
}
