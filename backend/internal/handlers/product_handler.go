package handlers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"tunisianet-scraper/internal/repository"
)

type ProductHandler struct {
	repo     *repository.ProductRepository
	catRepo  *repository.CategoryRepository
}

func NewProductHandler(repo *repository.ProductRepository, catRepo *repository.CategoryRepository) *ProductHandler {
	return &ProductHandler{repo: repo, catRepo: catRepo}
}

// List handles GET /api/products?category=&search=&source=&min_price=&max_price=&page=&page_size=
func (h *ProductHandler) List(c echo.Context) error {
	category := c.QueryParam("category")
	search := c.QueryParam("search")
	source := c.QueryParam("source")
	minPrice, _ := strconv.ParseFloat(c.QueryParam("min_price"), 64)
	maxPrice, _ := strconv.ParseFloat(c.QueryParam("max_price"), 64)
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	products, total, err := h.repo.List(category, search, source, minPrice, maxPrice, page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 24
	}
	return c.JSON(http.StatusOK, echo.Map{
		"products":  products,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// Get handles GET /api/products/:id
func (h *ProductHandler) Get(c echo.Context) error {
	id := c.Param("id")
	product, err := h.repo.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "product not found"})
	}
	return c.JSON(http.StatusOK, product)
}

// Categories handles GET /api/categories — returns the full taxonomy tree
// (all parent groups + every leaf), with product counts including zeros.
func (h *ProductHandler) Categories(c echo.Context) error {
	tree, err := h.catRepo.ListTree()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, tree)
}
