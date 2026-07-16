package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"tunisianet-scraper/internal/repository"
	"tunisianet-scraper/internal/services"
)

type AdminHandler struct {
	orchestrator *services.Orchestrator
	runRepo      *repository.ScrapeRunRepository
	productRepo  *repository.ProductRepository
}

func NewAdminHandler(o *services.Orchestrator, runRepo *repository.ScrapeRunRepository, productRepo *repository.ProductRepository) *AdminHandler {
	return &AdminHandler{orchestrator: o, runRepo: runRepo, productRepo: productRepo}
}

// StartScrape handles POST /api/admin/scrape — the "Lancer le scraping" button.
// It launches the full scrape in the background and returns immediately.
func (h *AdminHandler) StartScrape(c echo.Context) error {
	runID, err := h.orchestrator.StartFullScrape()
	if err != nil {
		return c.JSON(http.StatusConflict, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusAccepted, echo.Map{"run_id": runID, "status": "running"})
}

// Status handles GET /api/admin/scrape/status — polled by the admin UI.
func (h *AdminHandler) Status(c echo.Context) error {
	run, err := h.runRepo.GetLatest()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	total, _ := h.productRepo.Count()
	return c.JSON(http.StatusOK, echo.Map{
		"latest_run":     run,
		"is_running":     h.orchestrator.IsRunning(),
		"total_products": total,
	})
}

// History handles GET /api/admin/scrape/history
func (h *AdminHandler) History(c echo.Context) error {
	runs, err := h.runRepo.List(20)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, runs)
}
