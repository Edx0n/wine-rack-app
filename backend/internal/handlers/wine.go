package handlers

import (
	"net/http"
	"github.com/Edx0n/wine-rack-app/internal/models"
	"github.com/Edx0n/wine-rack-app/internal/store"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type WineHandler struct { s *store.Store }

func NewWineHandler() *WineHandler { return &WineHandler{s: store.New()} }

func (h *WineHandler) List(c echo.Context) error { return c.JSON(http.StatusOK, h.s.List()) }

func (h *WineHandler) Create(c echo.Context) error {
	w := new(models.Wine)
	if err := c.Bind(w); err != nil || w.Name == "" { return echo.NewHTTPError(http.StatusBadRequest) }
	w.ID = uuid.New().String()
	h.s.Save(*w)
	return c.JSON(http.StatusCreated, w)
}

func (h *WineHandler) Get(c echo.Context) error {
	w, ok := h.s.Get(c.Param("id"))
	if !ok { return echo.NewHTTPError(http.StatusNotFound) }
	return c.JSON(http.StatusOK, w)
}

func (h *WineHandler) Update(c echo.Context) error {
	w, ok := h.s.Get(c.Param("id"))
	if !ok { return echo.NewHTTPError(http.StatusNotFound) }
	if err := c.Bind(&w); err != nil { return echo.NewHTTPError(http.StatusBadRequest) }
	h.s.Save(w)
	return c.JSON(http.StatusOK, w)
}

func (h *WineHandler) Delete(c echo.Context) error {
	h.s.Delete(c.Param("id"))
	return c.NoContent(http.StatusNoContent)
}

func (h *WineHandler) GetStats(c echo.Context) error {
	wines := h.s.List()
	var total float64
	for _, w := range wines { total += w.Price }
	return c.JSON(http.StatusOK, map[string]interface{}{"count": len(wines), "totalValue": total})
}